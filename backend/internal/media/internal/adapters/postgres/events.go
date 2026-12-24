package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

var _ app.Events = (*Events)(nil)

// Events appends object facts to the outbox on the current transaction.
type Events struct {
	outbox *outbox.Store
}

func NewEvents(store *outbox.Store) *Events {
	return &Events{outbox: store}
}

func (e *Events) ObjectCommitted(ctx context.Context, obj domain.Object) error {
	return e.append(ctx, app.EventObjectCommitted, obj)
}

func (e *Events) ObjectRejected(ctx context.Context, obj domain.Object) error {
	return e.append(ctx, app.EventObjectRejected, obj)
}

func (e *Events) append(ctx context.Context, eventType string, obj domain.Object) error {
	payload, err := json.Marshal(map[string]string{
		"object_id":     string(obj.ID),
		"apartment_id":  string(obj.ApartmentID),
		"sha256":        obj.SHA256,
		"reject_reason": obj.RejectReason,
	})
	if err != nil {
		return fmt.Errorf("encode %s: %w", eventType, err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: eventType, Payload: payload})
}
