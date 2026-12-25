package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

var _ app.Events = (*Events)(nil)

// Events appends passport facts to the outbox on the current transaction.
type Events struct {
	outbox *outbox.Store
}

func NewEvents(store *outbox.Store) *Events {
	return &Events{outbox: store}
}

func (e *Events) ApplianceReplaced(ctx context.Context, appliance domain.Appliance) error {
	payload, err := json.Marshal(map[string]string{
		"apartment_id": string(appliance.ApartmentID),
		"appliance_id": string(appliance.ID),
		"name":         appliance.Name,
	})
	if err != nil {
		return fmt.Errorf("encode appliance.replaced: %w", err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: app.EventApplianceReplaced, Payload: payload})
}
