// Package natsx consumes replacement, maintenance, and payment facts.
package natsx

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

const (
	durableAppliance   = "history-appliance-replaced"
	durableMaintenance = "history-maintenance-completed"
	durablePayment     = "history-payment-settled"
)

type appliancePayload struct {
	ApartmentID string `json:"apartment_id"`
	ApplianceID string `json:"appliance_id"`
	Name        string `json:"name"`
}

type maintenancePayload struct {
	ApartmentID string `json:"apartment_id"`
	TaskID      string `json:"task_id"`
	Title       string `json:"title"`
}

type paymentPayload struct {
	ApartmentID string `json:"apartment_id"`
	Month       string `json:"month"`
}

// ConsumeFacts starts durable consumers for the three history kinds.
func ConsumeFacts(ctx context.Context, bus *natsx.Conn, box *inbox.Store, feed *app.Inbox, logger *slog.Logger) (func(), error) {
	stopAppliance, err := bus.Consume(ctx, durableAppliance, natsx.Subject(app.EventApplianceReplaced), handle(box, logger, func(ctx context.Context, env outbox.Envelope) error {
		var payload appliancePayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("appliance payload: %w", err)
		}
		return feed.ApplianceReplaced(ctx, payload.ApartmentID, payload.Name, env.ID)
	}))
	if err != nil {
		return nil, err
	}
	stopMaintenance, err := bus.Consume(ctx, durableMaintenance, natsx.Subject(app.EventMaintenanceCompleted), handle(box, logger, func(ctx context.Context, env outbox.Envelope) error {
		var payload maintenancePayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("maintenance payload: %w", err)
		}
		return feed.MaintenanceCompleted(ctx, payload.ApartmentID, payload.Title, env.ID)
	}))
	if err != nil {
		stopAppliance()
		return nil, err
	}
	stopPayment, err := bus.Consume(ctx, durablePayment, natsx.Subject(app.EventPaymentSettled), handle(box, logger, func(ctx context.Context, env outbox.Envelope) error {
		var payload paymentPayload
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("payment payload: %w", err)
		}
		return feed.PaymentSettled(ctx, payload.ApartmentID, payload.Month, env.ID)
	}))
	if err != nil {
		stopMaintenance()
		stopAppliance()
		return nil, err
	}
	return func() {
		stopPayment()
		stopMaintenance()
		stopAppliance()
	}, nil
}

func handle(box *inbox.Store, logger *slog.Logger, fn func(context.Context, outbox.Envelope) error) natsx.Handler {
	return func(ctx context.Context, msg natsx.Message) error {
		env, err := outbox.DecodeEnvelope(msg.Data)
		if err != nil {
			return err
		}
		id, err := uuid.Parse(env.ID)
		if err != nil {
			return fmt.Errorf("event id: %w", err)
		}
		if err := box.Process(ctx, id, env.Type, func(ctx context.Context) error {
			return fn(ctx, env)
		}); err != nil {
			return err
		}
		logger.InfoContext(ctx, "inbox recorded", "event_type", env.Type, "event_id", env.ID)
		return nil
	}
}
