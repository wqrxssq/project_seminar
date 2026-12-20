//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestTxManagerCommitAndRollback(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")
	mgr := postgres.NewTxManager(pool)

	t.Run("commit keeps the write", func(t *testing.T) {
		t.Parallel()
		err := mgr.WithinTx(t.Context(), func(ctx context.Context) error {
			tx, ok := postgres.TxFrom(ctx)
			require.True(t, ok)
			_, err := tx.Exec(ctx, "INSERT INTO app_meta (key, value) VALUES ('tx_commit', '1')")
			return err
		})
		require.NoError(t, err)

		var got string
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT value FROM app_meta WHERE key = 'tx_commit'").Scan(&got))
		assert.Equal(t, "1", got)
	})

	t.Run("error rolls the write back", func(t *testing.T) {
		t.Parallel()
		boom := errors.New("boom")
		err := mgr.WithinTx(t.Context(), func(ctx context.Context) error {
			tx, ok := postgres.TxFrom(ctx)
			require.True(t, ok)
			_, err := tx.Exec(ctx, "INSERT INTO app_meta (key, value) VALUES ('tx_rollback', '1')")
			require.NoError(t, err)
			return boom
		})
		require.ErrorIs(t, err, boom)

		var n int
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM app_meta WHERE key = 'tx_rollback'").Scan(&n))
		assert.Equal(t, 0, n)
	})

	t.Run("nested call joins the outer transaction", func(t *testing.T) {
		t.Parallel()
		err := mgr.WithinTx(t.Context(), func(ctx context.Context) error {
			outer, ok := postgres.TxFrom(ctx)
			require.True(t, ok)
			return mgr.WithinTx(ctx, func(ctx context.Context) error {
				inner, ok := postgres.TxFrom(ctx)
				require.True(t, ok)
				assert.Equal(t, outer, inner)
				_, err := inner.Exec(ctx, "INSERT INTO app_meta (key, value) VALUES ('tx_nested', '1')")
				return err
			})
		})
		require.NoError(t, err)

		var got string
		require.NoError(t, pool.QueryRow(t.Context(), "SELECT value FROM app_meta WHERE key = 'tx_nested'").Scan(&got))
		assert.Equal(t, "1", got)
	})
}
