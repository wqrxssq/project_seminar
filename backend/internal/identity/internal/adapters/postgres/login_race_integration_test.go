//go:build integration

package postgres_test

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/secrets"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

const raceWorkers = 8

func TestConcurrentCreateSessionIssuesOneSession(t *testing.T) {
	t.Parallel()
	env := newLoginEnv(t, "+79990001001")

	var okCount, rejectCount, otherCount atomic.Int32
	var wg sync.WaitGroup
	wg.Add(raceWorkers)
	for range raceWorkers {
		go func() {
			defer wg.Done()
			_, err := env.create.Handle(t.Context(), string(env.phone), env.code)
			switch {
			case err == nil:
				okCount.Add(1)
			case errors.Is(err, domain.ErrSignInRejected):
				rejectCount.Add(1)
			default:
				otherCount.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int32(1), okCount.Load())
	assert.Equal(t, int32(raceWorkers-1), rejectCount.Load())
	assert.Equal(t, int32(0), otherCount.Load())
	assert.Equal(t, 1, countRows(t, env.pool, "SELECT count(*) FROM sessions"))
	assert.Equal(t, 1, countRows(t, env.pool, "SELECT count(*) FROM users WHERE phone = $1", string(env.phone)))
}

func TestConcurrentRefreshRotatesOnce(t *testing.T) {
	t.Parallel()
	env := newLoginEnv(t, "+79990001002")
	created, err := env.create.Handle(t.Context(), string(env.phone), env.code)
	require.NoError(t, err)

	var okCount, rejectCount, otherCount atomic.Int32
	var wg sync.WaitGroup
	wg.Add(raceWorkers)
	for range raceWorkers {
		go func() {
			defer wg.Done()
			_, err := env.refresh.Handle(t.Context(), created.RefreshToken)
			switch {
			case err == nil:
				okCount.Add(1)
			case errors.Is(err, domain.ErrRefreshRejected):
				rejectCount.Add(1)
			default:
				otherCount.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int32(1), okCount.Load())
	assert.Equal(t, int32(raceWorkers-1), rejectCount.Load())
	assert.Equal(t, int32(0), otherCount.Load())
}

func TestConcurrentWrongCodesStayRejected(t *testing.T) {
	t.Parallel()
	env := newLoginEnv(t, "+79990001003")
	wrong := "000000"
	if env.code == wrong {
		wrong = "111111"
	}

	var rejectCount, otherCount atomic.Int32
	var wg sync.WaitGroup
	wg.Add(raceWorkers)
	for range raceWorkers {
		go func() {
			defer wg.Done()
			_, err := env.create.Handle(t.Context(), string(env.phone), wrong)
			if errors.Is(err, domain.ErrSignInRejected) {
				rejectCount.Add(1)
				return
			}
			otherCount.Add(1)
		}()
	}
	wg.Wait()

	assert.Equal(t, int32(raceWorkers), rejectCount.Load())
	assert.Equal(t, int32(0), otherCount.Load())
	assert.Equal(t, 0, countRows(t, env.pool, "SELECT count(*) FROM sessions"))

	rec, err := env.repo.GetSignInCode(t.Context(), env.phone)
	require.NoError(t, err)
	assert.LessOrEqual(t, rec.Attempts, domain.SignInMaxAttempts)
}

type loginEnv struct {
	pool    *pgxpool.Pool
	repo    *postgres.Repository
	create  *app.CreateSession
	refresh *app.RefreshSession
	phone   domain.Phone
	code    string
}

func newLoginEnv(t *testing.T, rawPhone string) loginEnv {
	t.Helper()
	pool := pgtest.New(t, "identity")
	repo := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	hasher := secrets.NewHasher("race-pepper")
	gen := secrets.NewGenerator()
	now := time.Now().UTC()
	phone := domain.Phone(rawPhone)
	code := "123456"
	require.NoError(t, repo.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:           phone,
		CodeHash:        hasher.Hash(phone, code),
		ExpiresAt:       now.Add(domain.SignInCodeTTL),
		SentAt:          now,
		SendCount:       1,
		WindowStartedAt: now,
	}))
	issuer := stubIssuer{}
	return loginEnv{
		pool:    pool,
		repo:    repo,
		create:  app.NewCreateSession(repo, tx, hasher, gen, issuer, wallClock{}),
		refresh: app.NewRefreshSession(repo, tx, gen, issuer, wallClock{}),
		phone:   phone,
		code:    code,
	}
}

func countRows(t *testing.T, pool *pgxpool.Pool, q string, args ...any) int {
	t.Helper()
	var n int
	require.NoError(t, pool.QueryRow(t.Context(), q, args...).Scan(&n))
	return n
}

type stubIssuer struct{}

func (stubIssuer) Issue(domain.UserID) (string, int, error) { return "stub", 900, nil }

func (stubIssuer) IssueSession(domain.UserID, domain.SessionID) (string, int, error) {
	return "access", 900, nil
}

type wallClock struct{}

func (wallClock) Now() time.Time { return time.Now() }
