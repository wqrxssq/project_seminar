//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

const (
	userA = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	userB = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
)

func TestMissingEntitlementIsNotFound(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "billing")
	repo := postgres.NewRepository(pool)
	userID, err := domain.ParseUserID(userA)
	require.NoError(t, err)

	_, err = repo.GetRecord(t.Context(), userID)
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestGrantPremiumAndUniqueReceipt(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "billing")
	repo := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	first, err := domain.ParseUserID(userA)
	require.NoError(t, err)
	second, err := domain.ParseUserID(userB)
	require.NoError(t, err)

	err = tx.WithinTx(t.Context(), func(ctx context.Context) error {
		return repo.GrantPremium(ctx, first, domain.StoreAppStore, "ok:unique", time.Now().UTC().AddDate(0, 1, 0))
	})
	require.NoError(t, err)

	rec, err := repo.GetRecord(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, domain.PlanPremium, rec.Plan)
	assert.False(t, rec.ExpiresAt.IsZero())

	err = tx.WithinTx(t.Context(), func(ctx context.Context) error {
		return repo.GrantPremium(ctx, second, domain.StoreAppStore, "ok:unique", time.Now().UTC().AddDate(0, 1, 0))
	})
	require.ErrorIs(t, err, domain.ErrReceiptUsed)

	_, err = repo.GetRecord(t.Context(), second)
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestReceiptUniquenessIsEnforcedBySchema(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "billing")
	_, err := pool.Exec(t.Context(),
		`INSERT INTO store_receipts (store, receipt, user_id) VALUES ('app_store', 'dup', $1)`,
		userA,
	)
	require.NoError(t, err)
	_, err = pool.Exec(t.Context(),
		`INSERT INTO store_receipts (store, receipt, user_id) VALUES ('app_store', 'dup', $1)`,
		userB,
	)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23505", pgErr.Code)
}

func TestPremiumRequiresExpiry(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "billing")
	_, err := pool.Exec(t.Context(),
		`INSERT INTO entitlements (user_id, plan) VALUES ($1, 'premium')`,
		userA,
	)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}

func TestRenewRevokeAndNotificationIdempotency(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "billing")
	repo := postgres.NewRepository(pool)
	tx := platformpg.NewTxManager(pool)
	userID, err := domain.ParseUserID(userA)
	require.NoError(t, err)
	expires := time.Now().UTC().AddDate(0, 1, 0)

	err = tx.WithinTx(t.Context(), func(ctx context.Context) error {
		return repo.GrantPremium(ctx, userID, domain.StoreGooglePlay, "ok:life", expires)
	})
	require.NoError(t, err)

	found, err := repo.UserByReceipt(t.Context(), domain.StoreGooglePlay, "ok:life")
	require.NoError(t, err)
	assert.Equal(t, userID, found)

	later := expires.AddDate(0, 1, 0)
	require.NoError(t, repo.SetPremiumUntil(t.Context(), userID, later))
	rec, err := repo.GetRecord(t.Context(), userID)
	require.NoError(t, err)
	assert.True(t, rec.ExpiresAt.After(expires.Add(-time.Second)))

	require.NoError(t, repo.RememberNotification(t.Context(), domain.StoreGooglePlay, "msg-1"))
	err = repo.RememberNotification(t.Context(), domain.StoreGooglePlay, "msg-1")
	require.ErrorIs(t, err, app.ErrNotificationSeen)

	err = tx.WithinTx(t.Context(), func(ctx context.Context) error {
		seen := repo.RememberNotification(ctx, domain.StoreGooglePlay, "msg-1")
		require.ErrorIs(t, seen, app.ErrNotificationSeen)
		return nil
	})
	require.NoError(t, err)

	require.NoError(t, repo.RevokePremium(t.Context(), userID))
	rec, err = repo.GetRecord(t.Context(), userID)
	require.NoError(t, err)
	assert.Equal(t, domain.PlanBase, rec.Plan)
	assert.True(t, rec.ExpiresAt.IsZero())
}
