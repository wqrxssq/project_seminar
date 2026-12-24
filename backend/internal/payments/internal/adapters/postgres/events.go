package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

var _ app.Events = (*Events)(nil)

// Events appends payment.settled to the outbox on the current transaction.
type Events struct {
	outbox *outbox.Store
}

func NewEvents(store *outbox.Store) *Events {
	return &Events{outbox: store}
}

func (e *Events) PaymentSettled(ctx context.Context, payment domain.Payment) error {
	payload, err := json.Marshal(map[string]string{
		"apartment_id": string(payment.ApartmentID),
		"month":        string(payment.Month),
	})
	if err != nil {
		return fmt.Errorf("encode payment.settled: %w", err)
	}
	return e.outbox.Append(ctx, outbox.Event{ID: uuid.New(), Type: app.EventPaymentSettled, Payload: payload})
}
