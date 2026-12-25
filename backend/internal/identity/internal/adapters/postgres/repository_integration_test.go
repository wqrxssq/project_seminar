//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func inTx(t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return tx
}

func TestLoginStoreRoundTrip(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "identity")
	repo := postgres.NewRepository(inTx(t, pool))
	now := time.Now().UTC().Truncate(time.Microsecond)

	user, err := repo.InsertUser(t.Context(), "+79991234567")
	require.NoError(t, err)
	got, err := repo.GetUserByPhone(t.Context(), "+79991234567")
	require.NoError(t, err)
	assert.Equal(t, user, got)

	require.NoError(t, repo.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:           "+79991234567",
		CodeHash:        "abc",
		ExpiresAt:       now.Add(domain.SignInCodeTTL),
		SentAt:          now,
		SendCount:       1,
		WindowStartedAt: now,
	}))
	rec, err := repo.GetSignInCode(t.Context(), "+79991234567")
	require.NoError(t, err)
	assert.Equal(t, "abc", rec.CodeHash)
	assert.False(t, rec.Consumed)

	session, err := repo.InsertSession(t.Context(), user.ID, "refresh-hash", now.Add(domain.RefreshTTL))
	require.NoError(t, err)
	assert.NotEqual(t, "plain-refresh", session.RefreshHash)

	require.NoError(t, repo.RotateSessionRefresh(t.Context(), session.ID, "refresh-hash-2", "refresh-hash", now.Add(domain.RefreshTTL)))
	_, err = repo.GetSessionByRefreshHash(t.Context(), "refresh-hash")
	require.ErrorIs(t, err, app.ErrNotFound)
	prev, err := repo.GetSessionByPrevRefreshHash(t.Context(), "refresh-hash")
	require.NoError(t, err)
	assert.Equal(t, session.ID, prev.ID)

	require.NoError(t, repo.UpsertDevice(t.Context(), user.ID, domain.PlatformIOS, "token-1", "UTC", now))
	require.NoError(t, repo.UpsertDevice(t.Context(), user.ID, domain.PlatformIOS, "token-2", "Europe/Moscow", now))
	device, err := repo.GetDevice(t.Context(), user.ID, domain.PlatformIOS)
	require.NoError(t, err)
	assert.Equal(t, "token-2", device.PushToken)
	assert.Equal(t, "Europe/Moscow", device.Timezone)
	listed, err := repo.ListUserDevices(t.Context(), user.ID)
	require.NoError(t, err)
	require.Len(t, listed, 1)
}

func TestConsumeSignInCodeIsSingleUse(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "identity")
	repo := postgres.NewRepository(inTx(t, pool))
	now := time.Now().UTC().Truncate(time.Microsecond)
	require.NoError(t, repo.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:           "+79991234567",
		CodeHash:        "abc",
		ExpiresAt:       now.Add(domain.SignInCodeTTL),
		SentAt:          now,
		SendCount:       1,
		WindowStartedAt: now,
	}))

	require.NoError(t, repo.ConsumeSignInCode(t.Context(), "+79991234567", now))
	err := repo.ConsumeSignInCode(t.Context(), "+79991234567", now)
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestIncrementSignInAttemptsStopsAtCap(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "identity")
	repo := postgres.NewRepository(inTx(t, pool))
	now := time.Now().UTC().Truncate(time.Microsecond)
	require.NoError(t, repo.SaveSignInCode(t.Context(), app.SignInRecord{
		Phone:           "+79991234567",
		CodeHash:        "abc",
		ExpiresAt:       now.Add(domain.SignInCodeTTL),
		SentAt:          now,
		SendCount:       1,
		WindowStartedAt: now,
	}))

	for want := 1; want <= domain.SignInMaxAttempts; want++ {
		got, err := repo.IncrementSignInAttempts(t.Context(), "+79991234567")
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
	_, err := repo.IncrementSignInAttempts(t.Context(), "+79991234567")
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestInsertUserReturnsExistingPhone(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "identity")
	repo := postgres.NewRepository(inTx(t, pool))

	first, err := repo.InsertUser(t.Context(), "+79991234567")
	require.NoError(t, err)
	second, err := repo.InsertUser(t.Context(), "+79991234567")
	require.NoError(t, err)
	assert.Equal(t, first, second)
}

func TestSchemaGuardsLoginInvariants(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "identity")

	t.Run("phone must be e164", func(t *testing.T) {
		t.Parallel()
		_, err := inTx(t, pool).Exec(t.Context(), "INSERT INTO users (phone) VALUES ('89991234567')")
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		assert.Equal(t, "users_phone_e164", pgErr.ConstraintName)
	})

	t.Run("phone is unique", func(t *testing.T) {
		t.Parallel()
		tx := inTx(t, pool)
		_, err := tx.Exec(t.Context(), "INSERT INTO users (phone) VALUES ('+79991234567')")
		require.NoError(t, err)
		_, err = tx.Exec(t.Context(), "INSERT INTO users (phone) VALUES ('+79991234567')")
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		assert.Equal(t, "users_phone_key", pgErr.ConstraintName)
	})

	t.Run("device platform", func(t *testing.T) {
		t.Parallel()
		tx := inTx(t, pool)
		var userID string
		require.NoError(t, tx.QueryRow(t.Context(), "INSERT INTO users (phone) VALUES ('+79990000001') RETURNING id").Scan(&userID))
		_, err := tx.Exec(t.Context(), "INSERT INTO devices (user_id, platform, push_token) VALUES ($1, 'web', 'x')", userID)
		var pgErr *pgconn.PgError
		require.ErrorAs(t, err, &pgErr)
		assert.Equal(t, "devices_platform", pgErr.ConstraintName)
	})
}
