//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

// inTx gives each subtest its own rolled-back transaction so they share
// one container without seeing each other's writes.
func inTx(t *testing.T, pool *pgxpool.Pool) pgx.Tx {
	t.Helper()
	tx, err := pool.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	return tx
}

func TestRepositoryAgainstMigratedSchema(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")

	t.Run("seed is a valid deck in display order", func(t *testing.T) {
		t.Parallel()
		rows, err := postgres.NewRepository(inTx(t, pool)).ListStories(t.Context())
		require.NoError(t, err)
		deck, err := domain.NewDeck(rows)
		require.NoError(t, err)
		assert.Equal(t, deck.Stories(), rows)
	})

	t.Run("get by id", func(t *testing.T) {
		t.Parallel()
		got, err := postgres.NewRepository(inTx(t, pool)).GetStory(t.Context(), domain.Insurance)
		require.NoError(t, err)
		assert.Equal(t, "Страховка", got.Title)
	})

	t.Run("missing row maps to domain error", func(t *testing.T) {
		t.Parallel()
		tx := inTx(t, pool)
		_, err := tx.Exec(t.Context(), "DELETE FROM stories WHERE id = 'registration'")
		require.NoError(t, err)
		_, err = postgres.NewRepository(tx).GetStory(t.Context(), domain.Registration)
		assert.ErrorIs(t, err, domain.ErrStoryNotFound)
	})
}

func TestSchemaGuardsDeckInvariant(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")

	tests := []struct {
		name       string
		sql        string
		constraint string
	}{
		{"unknown topic", "UPDATE stories SET id = 'taxes' WHERE id = 'insurance'", "stories_id_check"},
		{"position out of range", "UPDATE stories SET position = 5 WHERE id = 'insurance'", "stories_position_check"},
		{"duplicate position", "UPDATE stories SET position = 1 WHERE id = 'insurance'", "stories_position_key"},
		{"empty title", "UPDATE stories SET title = '' WHERE id = 'insurance'", "stories_title_check"},
		{"empty body", "UPDATE stories SET body = '' WHERE id = 'insurance'", "stories_body_check"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := inTx(t, pool).Exec(t.Context(), tt.sql)
			var pgErr *pgconn.PgError
			require.ErrorAs(t, err, &pgErr)
			assert.Equal(t, tt.constraint, pgErr.ConstraintName)
		})
	}
}
