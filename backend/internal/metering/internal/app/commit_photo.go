package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

const (
	// EventMeterRegistered opens the current month reading task in calendar (R6).
	EventMeterRegistered = "meter.registered"
	// EventReadingCommitted closes that meter's reading task in calendar (R6).
	EventReadingCommitted = "reading.committed"
	// EventObjectCommitted is emitted by media after the bytes match the reservation.
	EventObjectCommitted = "object.committed"
	// EventObjectRejected is emitted by media when size, type, or hash fail.
	EventObjectRejected = "object.rejected"
)

// CommitPhoto applies object.committed or object.rejected to a pending upload.
type CommitPhoto struct {
	store  Store
	tx     TxManager
	events Events
}

func NewCommitPhoto(store Store, tx TxManager, events Events) *CommitPhoto {
	return &CommitPhoto{store: store, tx: tx, events: events}
}

// HandleCommitted promotes the pending upload to the current month row.
func (uc *CommitPhoto) HandleCommitted(ctx context.Context, rawObjectID, rawApartmentID string) error {
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return err
	}
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		pending, err := uc.store.GetUploadByObject(ctx, objectID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil
			}
			return fmt.Errorf("load pending upload: %w", err)
		}
		reading, err := domain.NewCommitted(pending.MeterID, pending.Month, pending.Value, pending.ReadOn, pending.PhotoObjectID)
		if err != nil {
			return err
		}
		if err := uc.store.UpsertReading(ctx, reading); err != nil {
			return fmt.Errorf("commit reading: %w", err)
		}
		if err := uc.store.DeleteUploadByObject(ctx, objectID); err != nil {
			return fmt.Errorf("drop pending upload: %w", err)
		}
		if err := uc.events.ReadingCommitted(ctx, apartmentID, reading); err != nil {
			return fmt.Errorf("reading committed: %w", err)
		}
		return nil
	})
}

// HandleRejected drops the pending upload and leaves the current month row.
func (uc *CommitPhoto) HandleRejected(ctx context.Context, rawObjectID string) error {
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.DeleteUploadByObject(ctx, objectID); err != nil {
			return fmt.Errorf("drop rejected upload: %w", err)
		}
		return nil
	})
}
