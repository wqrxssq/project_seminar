// Package natsx consumes task.due through the platform inbox.
package natsx

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

const durableDue = "notification-task-due"

type duePayload struct {
	TaskID       string   `json:"task_id"`
	Type         string   `json:"type"`
	DueOn        string   `json:"due_on"`
	RecipientIDs []string `json:"recipient_ids"`
}

// ConsumeDue starts the durable consumer for task.due.
func ConsumeDue(ctx context.Context, bus *natsx.Conn, box *inbox.Store, deliver *app.DeliverTaskDue, logger *slog.Logger) (func(), error) {
	return bus.Consume(ctx, durableDue, natsx.Subject(app.EventTaskDue), func(ctx context.Context, msg natsx.Message) error {
		env, err := outbox.DecodeEnvelope(msg.Data)
		if err != nil {
			return err
		}
		id, err := uuid.Parse(env.ID)
		if err != nil {
			return fmt.Errorf("event id: %w", err)
		}
		var payload duePayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("task.due payload: %w", err)
		}
		if err := box.Process(ctx, id, env.Type, func(ctx context.Context) error {
			return deliver.Handle(ctx, app.TaskDue{
				TaskID: payload.TaskID, Type: payload.Type, DueOn: payload.DueOn, RecipientIDs: payload.RecipientIDs,
			})
		}); err != nil {
			return err
		}
		logger.InfoContext(ctx, "inbox recorded", "event_type", env.Type, "event_id", env.ID)
		return nil
	})
}
