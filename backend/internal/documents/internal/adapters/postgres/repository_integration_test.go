//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestDocumentVisibilityAndStatusAreEnforced(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "documents")
	repo := postgres.NewRepository(pool)

	doc, err := domain.NewAwaiting(
		"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		"bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
		"гарантия", domain.TypeWarranty, domain.VisibilityOwnSide, "2026-11-30",
		"cccccccc-cccc-4ccc-8ccc-cccccccccccc", domain.RoleTenant, 1,
		"dddddddd-dddd-4ddd-8ddd-dddddddddddd",
	)
	require.NoError(t, err)
	require.NoError(t, repo.Insert(t.Context(), doc))

	got, err := repo.GetByObject(t.Context(), doc.ObjectID)
	require.NoError(t, err)
	assert.Equal(t, domain.StatusAwaiting, got.Status)

	_, err = pool.Exec(t.Context(), `UPDATE documents SET visibility = 'public' WHERE id = $1`, string(doc.ID))
	var pgErr *pgconn.PgError
	require.ErrorAs(t, err, &pgErr)
	assert.Equal(t, "23514", pgErr.Code)
}
