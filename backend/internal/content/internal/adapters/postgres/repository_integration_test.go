//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestRepositoryAgainstMigratedSchema(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")
	repo := postgres.NewRepository(pool)

	t.Run("seed is a valid deck in display order", func(t *testing.T) {
		rows, err := repo.ListStories(t.Context())
		require.NoError(t, err)
		deck, err := domain.NewDeck(rows)
		require.NoError(t, err)
		assert.Equal(t, deck.Stories(), rows)
	})

	t.Run("get by id", func(t *testing.T) {
		got, err := repo.GetStory(t.Context(), domain.Insurance)
		require.NoError(t, err)
		assert.Equal(t, "Страховка", got.Title)
	})

	t.Run("missing row maps to domain error", func(t *testing.T) {
		_, err := pool.Exec(t.Context(), "DELETE FROM stories WHERE id = 'registration'")
		require.NoError(t, err)
		_, err = repo.GetStory(t.Context(), domain.Registration)
		assert.ErrorIs(t, err, domain.ErrStoryNotFound)
	})

	t.Run("schema rejects a fifth topic", func(t *testing.T) {
		_, err := pool.Exec(t.Context(),
			"INSERT INTO stories (id, position, title, body) VALUES ('taxes', 5, 't', 'b')")
		assert.Error(t, err)
	})
}
