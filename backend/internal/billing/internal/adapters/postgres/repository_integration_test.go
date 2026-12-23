//go:build integration

package postgres_test

import (
	"context"
	"testing"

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

	_, err = repo.GetPlan(t.Context(), userID)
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
		return repo.GrantPremium(ctx, first, domain.StoreAppStore, "ok:unique")
	})
	require.NoError(t, err)

	plan, err := repo.GetPlan(t.Context(), first)
	require.NoError(t, err)
	assert.Equal(t, domain.PlanPremium, plan)

	err = tx.WithinTx(t.Context(), func(ctx context.Context) error {
		return repo.GrantPremium(ctx, second, domain.StoreAppStore, "ok:unique")
	})
	require.ErrorIs(t, err, domain.ErrReceiptUsed)

	_, err = repo.GetPlan(t.Context(), second)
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
