//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

const apartmentID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"

func TestApartmentLifecycle(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	repo := postgres.NewRepository(pool)
	id, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)

	apt, err := domain.NewApartment(id)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), apt))

	got, err := repo.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusProvisioning, got.Status)

	listed, err := repo.ListActiveByIDs(t.Context(), []domain.ApartmentID{id})
	require.NoError(t, err)
	assert.Empty(t, listed)

	require.NoError(t, repo.Activate(t.Context(), id))
	require.NoError(t, repo.Activate(t.Context(), id))
	got, err = repo.Get(t.Context(), id)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusActive, got.Status)

	listed, err = repo.ListActiveByIDs(t.Context(), []domain.ApartmentID{id})
	require.NoError(t, err)
	require.Len(t, listed, 1)
}

func TestDeleteProvisioningLeavesActive(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	repo := postgres.NewRepository(pool)
	id, err := domain.ParseApartmentID(apartmentID)
	require.NoError(t, err)
	apt, err := domain.NewApartment(id)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), apt))
	require.NoError(t, repo.Activate(t.Context(), id))
	require.NoError(t, repo.DeleteProvisioning(t.Context(), id))

	_, err = repo.Get(t.Context(), id)
	require.NoError(t, err)
}

func TestSchemaRejectsUnknownStatus(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "passport")
	_, err := pool.Exec(t.Context(), `INSERT INTO apartments (id, status) VALUES ($1, 'closed')`, apartmentID)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}

func TestGetMissingApartment(t *testing.T) {
	t.Parallel()
	repo := postgres.NewRepository(pgtest.New(t, "passport"))
	_, err := repo.Get(t.Context(), apartmentID)
	require.ErrorIs(t, err, app.ErrNotFound)
}
