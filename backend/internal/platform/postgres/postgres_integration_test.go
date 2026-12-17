//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestConnectSetsStatementTimeout(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")

	var got string
	require.NoError(t, pool.QueryRow(t.Context(), "SHOW statement_timeout").Scan(&got))
	assert.Equal(t, postgres.DefaultStatementTimeout, got)

	_, err := pool.Exec(t.Context(), "SET statement_timeout = '50ms'; SELECT pg_sleep(1)")
	assert.ErrorContains(t, err, "statement timeout")
}
