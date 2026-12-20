package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

var errStubUnused = errors.New("stub unused")

func TestTxFromEmptyContext(t *testing.T) {
	t.Parallel()
	_, ok := postgres.TxFrom(t.Context())
	assert.False(t, ok)
}

func TestDBFallsBackWithoutTx(t *testing.T) {
	t.Parallel()
	fallback := stubDB{}
	got := postgres.DB(t.Context(), fallback)
	assert.Equal(t, fallback, got)
}

type stubDB struct{}

func (stubDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (stubDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errStubUnused
}

func (stubDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}
