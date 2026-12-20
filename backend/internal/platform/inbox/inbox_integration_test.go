//go:build integration

package inbox_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestProcessRunsOnce(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")
	store := inbox.NewStore(pool, postgres.NewTxManager(pool))
	id := uuid.New()

	var calls atomic.Int32
	fn := func(context.Context) error {
		calls.Add(1)
		return nil
	}

	require.NoError(t, store.Process(t.Context(), id, "content.deck.ready", fn))
	require.NoError(t, store.Process(t.Context(), id, "content.deck.ready", fn))
	assert.Equal(t, int32(1), calls.Load())

	var n int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM inbox WHERE event_id = $1", id).Scan(&n))
	assert.Equal(t, 1, n)
}
