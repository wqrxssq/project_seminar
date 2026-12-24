// Package natsx consumes media object events through the platform inbox.
package natsx

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

const (
	durableCommitted = "metering-object-committed"
	durableRejected  = "metering-object-rejected"
)

type objectPayload struct {
	ObjectID    string `json:"object_id"`
	ApartmentID string `json:"apartment_id"`
}

// ConsumeObjects starts durable consumers for object.committed and object.rejected.
func ConsumeObjects(ctx context.Context, bus *natsx.Conn, box *inbox.Store, commit *app.CommitPhoto, logger *slog.Logger) (func(), error) {
	stopCommitted, err := bus.Consume(ctx, durableCommitted, natsx.Subject(app.EventObjectCommitted), handle(box, logger, func(ctx context.Context, payload objectPayload) error {
		return commit.HandleCommitted(ctx, payload.ObjectID, payload.ApartmentID)
	}))
	if err != nil {
		return nil, err
	}
	stopRejected, err := bus.Consume(ctx, durableRejected, natsx.Subject(app.EventObjectRejected), handle(box, logger, func(ctx context.Context, payload objectPayload) error {
		return commit.HandleRejected(ctx, payload.ObjectID)
	}))
	if err != nil {
		stopCommitted()
		return nil, err
	}
	return func() {
		stopRejected()
		stopCommitted()
	}, nil
}

func handle(box *inbox.Store, logger *slog.Logger, fn func(context.Context, objectPayload) error) natsx.Handler {
	return func(ctx context.Context, msg natsx.Message) error {
		env, err := outbox.DecodeEnvelope(msg.Data)
		if err != nil {
			return err
		}
		id, err := uuid.Parse(env.ID)
		if err != nil {
			return fmt.Errorf("event id: %w", err)
		}
		var payload objectPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("object payload: %w", err)
		}
		if err := box.Process(ctx, id, env.Type, func(ctx context.Context) error {
			return fn(ctx, payload)
		}); err != nil {
			return err
		}
		logger.InfoContext(ctx, "inbox recorded", "event_type", env.Type, "event_id", env.ID)
		return nil
	}
}
