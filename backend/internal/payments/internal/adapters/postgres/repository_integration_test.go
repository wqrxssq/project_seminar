//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestPaymentStatusIsEnforcedAndUploadDoesNotCloseMonth(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "payments")
	repo := postgres.NewRepository(pool)

	open := domain.Open("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", "2026-12")
	require.NoError(t, repo.UpsertPayment(t.Context(), open))
	require.NoError(t, repo.UpsertUpload(t.Context(), open.ApartmentID, open.Month, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"))

	got, err := repo.GetPayment(t.Context(), open.ApartmentID, open.Month)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusOpen, got.Status)

	_, err = pool.Exec(t.Context(), `UPDATE payments SET status = 'paid' WHERE apartment_id = $1`, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)

	_, err = repo.GetUploadByObject(t.Context(), "cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	require.ErrorIs(t, err, app.ErrNotFound)
}
