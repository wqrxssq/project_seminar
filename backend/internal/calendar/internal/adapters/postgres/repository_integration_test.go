//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestReadingTaskMonthIsUnique(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "calendar")
	repo := postgres.NewRepository(pool)
	apartmentID := domain.ApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	meterID := domain.MeterID("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	require.NoError(t, repo.UpsertApartment(t.Context(), apartmentID))
	require.NoError(t, repo.UpsertMeter(t.Context(), apartmentID, meterID))

	first := domain.Task{
		ID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", ApartmentID: apartmentID, Kind: domain.KindReading,
		Status: domain.StatusOpen, Month: "2026-12", DueOn: "2026-12-31", MeterID: meterID,
	}
	require.NoError(t, repo.InsertTask(t.Context(), first))
	second := first
	second.ID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	err := repo.InsertTask(t.Context(), second)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23505", pgErr.Code)

	got, err := repo.GetReadingTask(t.Context(), apartmentID, meterID, "2026-12")
	require.NoError(t, err)
	assert.Equal(t, first.ID, got.ID)
}

func TestDocumentFactWithoutExpiryHasNoTaskLookup(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "calendar")
	repo := postgres.NewRepository(pool)
	apartmentID := domain.ApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	require.NoError(t, repo.UpsertApartment(t.Context(), apartmentID))
	require.NoError(t, repo.UpsertDocumentFact(t.Context(), domain.DocumentFact{
		DocumentID: "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", ApartmentID: apartmentID,
		Visibility: domain.VisibilityBoth, AuthorUserID: "ffffffff-ffff-4fff-8fff-ffffffffffff",
		AuthorRole: domain.RoleLandlord, TenantGeneration: 1,
	}))
	_, err := repo.GetDocumentTask(t.Context(), "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee")
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestDocumentTaskRescheduleMovesDueAndReopens(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "calendar")
	repo := postgres.NewRepository(pool)
	apartmentID := domain.ApartmentID("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	documentID := domain.DocumentID("eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee")
	require.NoError(t, repo.UpsertApartment(t.Context(), apartmentID))

	first := domain.Task{
		ID: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", ApartmentID: apartmentID, Kind: domain.KindDocument,
		Status: domain.StatusOpen, Month: "2026-11", DueOn: "2026-11-16", DocumentID: documentID,
	}
	require.NoError(t, repo.InsertTask(t.Context(), first))
	require.NoError(t, repo.RescheduleDocumentTask(t.Context(), first.ID, "2026-12", "2026-12-06"))

	got, err := repo.GetDocumentTask(t.Context(), documentID)
	require.NoError(t, err)
	assert.Equal(t, first.ID, got.ID)
	assert.Equal(t, domain.StatusOpen, got.Status)
	assert.Equal(t, domain.Month("2026-12"), got.Month)
	assert.Equal(t, domain.Date("2026-12-06"), got.DueOn)

	require.NoError(t, repo.CloseTask(t.Context(), first.ID))
	require.NoError(t, repo.RescheduleDocumentTask(t.Context(), first.ID, "2027-01", "2027-01-01"))
	got, err = repo.GetDocumentTask(t.Context(), documentID)
	require.NoError(t, err)
	assert.Equal(t, first.ID, got.ID)
	assert.Equal(t, domain.StatusOpen, got.Status)
	assert.Equal(t, domain.Month("2027-01"), got.Month)
	assert.Equal(t, domain.Date("2027-01-01"), got.DueOn)

	second := first
	second.ID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"
	err = repo.InsertTask(t.Context(), second)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23505", pgErr.Code)
}
