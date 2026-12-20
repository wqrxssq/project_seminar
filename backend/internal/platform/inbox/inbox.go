// Package inbox records processed event ids so a second JetStream delivery
// of the same fact is a no-op.
package inbox

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
)

// Store writes inbox rows.
type Store struct {
	pool *pgxpool.Pool
	tx   *postgres.TxManager
}

// NewStore returns a store bound to the service pool.
func NewStore(pool *pgxpool.Pool, tx *postgres.TxManager) *Store {
	return &Store{pool: pool, tx: tx}
}

// Process runs fn once for eventID. A duplicate delivery returns nil
// without calling fn.
func (s *Store) Process(ctx context.Context, eventID uuid.UUID, eventType string, fn func(context.Context) error) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		db := postgres.DB(ctx, s.pool)
		tag, err := db.Exec(ctx, `
			INSERT INTO inbox (event_id, event_type)
			VALUES ($1, $2)
			ON CONFLICT (event_id) DO NOTHING`,
			eventID, eventType)
		if err != nil {
			return fmt.Errorf("insert inbox %s: %w", eventID, err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		if fn == nil {
			return nil
		}
		return fn(ctx)
	})
}
