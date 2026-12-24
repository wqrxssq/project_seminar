package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

var _ app.Events = (*Events)(nil)

// Events appends task.due to the outbox on the current transaction.
type Events struct {
	outbox *outbox.Store
}

func NewEvents(store *outbox.Store) *Events {
	return &Events{outbox: store}
}

func (e *Events) MaintenanceCompleted(ctx context.Context, done app.MaintenanceCompleted) error {
	payload, err := json.Marshal(map[string]string{
		"task_id":      string(done.TaskID),
		"apartment_id": string(done.ApartmentID),
		"title":        done.Title,
	})
	if err != nil {
		return fmt.Errorf("encode maintenance.completed: %w", err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: app.EventMaintenanceCompleted, Payload: payload})
}

func (e *Events) TaskDue(ctx context.Context, due app.TaskDue) error {
	recipients := make([]string, 0, len(due.RecipientIDs))
	for _, id := range due.RecipientIDs {
		recipients = append(recipients, string(id))
	}
	payload, err := json.Marshal(map[string]any{
		"task_id":       string(due.TaskID),
		"apartment_id":  string(due.ApartmentID),
		"kind":          string(due.Kind),
		"type":          due.Type,
		"due_on":        string(due.DueOn),
		"recipient_ids": recipients,
	})
	if err != nil {
		return fmt.Errorf("encode task.due: %w", err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: app.EventTaskDue, Payload: payload})
}
