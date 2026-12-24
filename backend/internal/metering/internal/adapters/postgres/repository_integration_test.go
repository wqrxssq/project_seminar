//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestReadingMonthIsUniqueAndUploadDoesNotReplaceCurrent(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "metering")
	repo := postgres.NewRepository(pool)

	meter, err := domain.NewMeter(
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		domain.KindCustom,
		"отопление",
	)
	require.NoError(t, err)
	require.NoError(t, repo.InsertMeter(t.Context(), meter))

	first, err := domain.NewCommitted(meter.ID, "2026-12", 10, "2026-12-01", "")
	require.NoError(t, err)
	require.NoError(t, repo.UpsertReading(t.Context(), first))

	pending, err := domain.NewAwaiting(meter.ID, "2026-12", 11, "2026-12-02", "cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	require.NoError(t, err)
	require.NoError(t, repo.UpsertUpload(t.Context(), pending))

	got, err := repo.GetReading(t.Context(), meter.ID, "2026-12")
	require.NoError(t, err)
	assert.InDelta(t, 10, got.Value, 0)

	second, err := domain.NewCommitted(meter.ID, "2026-12", 12, "2026-12-03", "")
	require.NoError(t, err)
	require.NoError(t, repo.UpsertReading(t.Context(), second))
	listed, err := repo.ListReadings(t.Context(), meter.ID)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.InDelta(t, 12, listed[0].Value, 0)

	_, err = repo.GetMeter(t.Context(), meter.ApartmentID, "dddddddd-dddd-4ddd-8ddd-dddddddddddd")
	require.ErrorIs(t, err, app.ErrNotFound)
}

func TestMeterKindAndReadingMonthAreEnforcedBySchema(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "metering")

	_, err := pool.Exec(t.Context(),
		`INSERT INTO meters (id, apartment_id, kind, name) VALUES ($1, $2, 'water', '')`,
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	)
	require.Error(t, err)
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)

	_, err = pool.Exec(t.Context(),
		`INSERT INTO meters (id, apartment_id, kind, name) VALUES ($1, $2, 'electricity', '')`,
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
	)
	require.NoError(t, err)
	_, err = pool.Exec(t.Context(),
		`INSERT INTO readings (meter_id, month, value, read_on) VALUES ($1, '2026-13', 1, '2026-12-01')`,
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
	)
	require.Error(t, err)
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}
