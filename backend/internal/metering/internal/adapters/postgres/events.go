package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

var _ app.Events = (*Events)(nil)

// Events appends metering facts to the outbox on the current transaction.
type Events struct {
	outbox *outbox.Store
}

func NewEvents(store *outbox.Store) *Events {
	return &Events{outbox: store}
}

func (e *Events) MeterRegistered(ctx context.Context, meter domain.Meter) error {
	payload, err := json.Marshal(map[string]string{
		"meter_id":     string(meter.ID),
		"apartment_id": string(meter.ApartmentID),
		"kind":         string(meter.Kind),
		"name":         meter.Name,
	})
	if err != nil {
		return fmt.Errorf("encode meter.registered: %w", err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: app.EventMeterRegistered, Payload: payload})
}

func (e *Events) ReadingCommitted(ctx context.Context, apartmentID domain.ApartmentID, reading domain.Reading) error {
	payload, err := json.Marshal(map[string]string{
		"meter_id":        string(reading.MeterID),
		"apartment_id":    string(apartmentID),
		"month":           string(reading.Month),
		"photo_object_id": string(reading.PhotoObjectID),
	})
	if err != nil {
		return fmt.Errorf("encode reading.committed: %w", err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: app.EventReadingCommitted, Payload: payload})
}
