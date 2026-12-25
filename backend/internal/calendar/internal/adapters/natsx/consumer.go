// Package natsx consumes metering, payment, and document facts through the platform inbox.
package natsx

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"

	"github.com/google/uuid"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

const (
	durableMeter    = "calendar-meter-registered"
	durableReading  = "calendar-reading-committed"
	durablePayment  = "calendar-payment-settled"
	durableDocument = "calendar-document-dated"
)

type meterPayload struct {
	MeterID     string `json:"meter_id"`
	ApartmentID string `json:"apartment_id"`
}

type readingPayload struct {
	MeterID     string `json:"meter_id"`
	ApartmentID string `json:"apartment_id"`
	Month       string `json:"month"`
}

type paymentPayload struct {
	ApartmentID string `json:"apartment_id"`
	Month       string `json:"month"`
}

type documentPayload struct {
	DocumentID       string `json:"document_id"`
	ApartmentID      string `json:"apartment_id"`
	ExpiresOn        string `json:"expires_on"`
	Visibility       string `json:"visibility"`
	AuthorUserID     string `json:"author_user_id"`
	AuthorRole       string `json:"author_role"`
	TenantGeneration int    `json:"tenant_generation"`
	Deleted          bool   `json:"deleted"`
}

// ConsumeFacts starts durable consumers for calendar inbox events.
func ConsumeFacts(ctx context.Context, bus *natsx.Conn, box *inbox.Store, inboxUC *app.Inbox, logger *slog.Logger) (func(), error) {
	stops := make([]func(), 0, 4)
	stopAll := func() {
		for _, stop := range slices.Backward(stops) {
			stop()
		}
	}
	start := func(durable, eventType string, h natsx.Handler) error {
		stop, err := bus.Consume(ctx, durable, natsx.Subject(eventType), h)
		if err != nil {
			stopAll()
			return err
		}
		stops = append(stops, stop)
		return nil
	}
	if err := start(durableMeter, app.EventMeterRegistered, handle(box, logger, func(ctx context.Context, raw json.RawMessage) error {
		var payload meterPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return fmt.Errorf("meter.registered payload: %w", err)
		}
		return inboxUC.MeterRegistered(ctx, payload.ApartmentID, payload.MeterID)
	})); err != nil {
		return nil, err
	}
	if err := start(durableReading, app.EventReadingCommitted, handle(box, logger, func(ctx context.Context, raw json.RawMessage) error {
		var payload readingPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return fmt.Errorf("reading.committed payload: %w", err)
		}
		return inboxUC.ReadingCommitted(ctx, payload.ApartmentID, payload.MeterID, payload.Month)
	})); err != nil {
		return nil, err
	}
	if err := start(durablePayment, app.EventPaymentSettled, handle(box, logger, func(ctx context.Context, raw json.RawMessage) error {
		var payload paymentPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return fmt.Errorf("payment.settled payload: %w", err)
		}
		return inboxUC.PaymentSettled(ctx, payload.ApartmentID, payload.Month)
	})); err != nil {
		return nil, err
	}
	if err := start(durableDocument, app.EventDocumentDated, handle(box, logger, func(ctx context.Context, raw json.RawMessage) error {
		var payload documentPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return fmt.Errorf("document.dated payload: %w", err)
		}
		return inboxUC.ApplyDocumentDated(ctx, app.DocumentDated{
			DocumentID: payload.DocumentID, ApartmentID: payload.ApartmentID, ExpiresOn: payload.ExpiresOn,
			Visibility: payload.Visibility, AuthorUserID: payload.AuthorUserID, AuthorRole: payload.AuthorRole,
			TenantGeneration: payload.TenantGeneration, Deleted: payload.Deleted,
		})
	})); err != nil {
		return nil, err
	}
	return stopAll, nil
}

func handle(box *inbox.Store, logger *slog.Logger, fn func(context.Context, json.RawMessage) error) natsx.Handler {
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
			return fn(ctx, env.Payload)
		}); err != nil {
			return err
		}
		logger.InfoContext(ctx, "inbox recorded", "event_type", env.Type, "event_id", env.ID)
		return nil
	}
}
