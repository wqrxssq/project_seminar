//go:build integration

package postgres_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestHistoryKindIsEnforcedAndSourceKeyIsUnique(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "history")
	repo := postgres.NewRepository(pool)

	entry := domain.Entry{
		ID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", ApartmentID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		Kind: domain.KindApplianceReplaced, At: time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC),
		Text: "Замена техники: Холодильник", SourceKey: "evt-1",
	}
	require.NoError(t, repo.Insert(t.Context(), entry))
	entry.ID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
	require.NoError(t, repo.Insert(t.Context(), entry))

	listed, err := repo.List(t.Context(), entry.ApartmentID)
	require.NoError(t, err)
	require.Len(t, listed, 1)

	_, err = pool.Exec(t.Context(), `UPDATE history_entries SET kind = 'other' WHERE apartment_id = $1`, string(entry.ApartmentID))
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}
