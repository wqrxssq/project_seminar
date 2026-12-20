// Package natsx consumes content events through the platform inbox.
package natsx

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

const durableDeckReady = "content-deck-ready"

// ConsumeDeckReady starts the durable consumer for the example event.
func ConsumeDeckReady(ctx context.Context, bus *natsx.Conn, box *inbox.Store, logger *slog.Logger) (func(), error) {
	return bus.Consume(ctx, durableDeckReady, natsx.Subject(app.EventDeckReady), func(ctx context.Context, msg natsx.Message) error {
		env, err := outbox.DecodeEnvelope(msg.Data)
		if err != nil {
			return err
		}
		id, err := uuid.Parse(env.ID)
		if err != nil {
			return fmt.Errorf("event id: %w", err)
		}
		if err := box.Process(ctx, id, env.Type, nil); err != nil {
			return err
		}
		logger.InfoContext(ctx, "inbox recorded", "event_type", env.Type, "event_id", env.ID)
		return nil
	})
}
