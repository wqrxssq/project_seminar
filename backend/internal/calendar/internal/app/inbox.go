package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

// Inbox applies metering, payment, and document facts to the task projection.
type Inbox struct {
	store Store
	ids   IDGenerator
	clock Clock
	tx    TxManager
}

func NewInbox(store Store, ids IDGenerator, clock Clock, tx TxManager) *Inbox {
	return &Inbox{store: store, ids: ids, clock: clock, tx: tx}
}

func (uc *Inbox) MeterRegistered(ctx context.Context, rawApartmentID, rawMeterID string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	meterID, err := domain.ParseMeterID(rawMeterID)
	if err != nil {
		return err
	}
	month := domain.MonthOf(uc.clock.Today())
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpsertApartment(ctx, apartmentID); err != nil {
			return fmt.Errorf("remember apartment: %w", err)
		}
		if err := uc.store.UpsertMeter(ctx, apartmentID, meterID); err != nil {
			return fmt.Errorf("remember meter: %w", err)
		}
		return ensureMonth(ctx, uc.store, uc.ids, apartmentID, month)
	})
}

func (uc *Inbox) ReadingCommitted(ctx context.Context, rawApartmentID, rawMeterID, rawMonth string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	meterID, err := domain.ParseMeterID(rawMeterID)
	if err != nil {
		return err
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpsertApartment(ctx, apartmentID); err != nil {
			return fmt.Errorf("remember apartment: %w", err)
		}
		if _, err := uc.store.GetMeter(ctx, meterID); errors.Is(err, ErrNotFound) {
			if err := uc.store.UpsertMeter(ctx, apartmentID, meterID); err != nil {
				return fmt.Errorf("remember meter: %w", err)
			}
		} else if err != nil {
			return fmt.Errorf("load meter: %w", err)
		}
		if err := uc.store.UpsertCommittedReading(ctx, meterID, month); err != nil {
			return fmt.Errorf("store reading: %w", err)
		}
		due, err := domain.LastDay(month)
		if err != nil {
			return err
		}
		return ensureReadingTask(ctx, uc.store, uc.ids, apartmentID, meterID, month, due)
	})
}

func (uc *Inbox) PaymentSettled(ctx context.Context, rawApartmentID, rawMonth string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpsertApartment(ctx, apartmentID); err != nil {
			return fmt.Errorf("remember apartment: %w", err)
		}
		if err := uc.store.UpsertSettledPayment(ctx, apartmentID, month); err != nil {
			return fmt.Errorf("store payment: %w", err)
		}
		due, err := domain.LastDay(month)
		if err != nil {
			return err
		}
		return ensurePaymentTask(ctx, uc.store, uc.ids, apartmentID, month, due, true)
	})
}

// DocumentDated is the calendar inbox contract until documents exists (R7).
type DocumentDated struct {
	DocumentID       string
	ApartmentID      string
	ExpiresOn        string
	Visibility       string
	AuthorUserID     string
	AuthorRole       string
	TenantGeneration int
	Deleted          bool
}

func (uc *Inbox) ApplyDocumentDated(ctx context.Context, in DocumentDated) error {
	documentID, err := domain.ParseDocumentID(in.DocumentID)
	if err != nil {
		return err
	}
	apartmentID, err := domain.ParseApartmentID(in.ApartmentID)
	if err != nil {
		return err
	}
	authorID, err := domain.ParseUserID(in.AuthorUserID)
	if err != nil {
		return err
	}
	role, err := domain.ParseRole(in.AuthorRole)
	if err != nil {
		return err
	}
	visibility := in.Visibility
	if visibility == "" {
		visibility = domain.VisibilityBoth
	}
	if visibility != domain.VisibilityBoth && visibility != domain.VisibilityOwnSide {
		return domain.ErrInvalidKind
	}
	var expires domain.Date
	if in.ExpiresOn != "" {
		expires, err = domain.ParseDate(in.ExpiresOn)
		if err != nil {
			return err
		}
	}
	generation := max(in.TenantGeneration, 1)
	fact := domain.DocumentFact{
		DocumentID: documentID, ApartmentID: apartmentID, ExpiresOn: expires,
		Visibility: visibility, AuthorUserID: authorID, AuthorRole: role,
		TenantGeneration: generation, Deleted: in.Deleted,
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpsertApartment(ctx, apartmentID); err != nil {
			return fmt.Errorf("remember apartment: %w", err)
		}
		if err := uc.store.UpsertDocumentFact(ctx, fact); err != nil {
			return fmt.Errorf("store document: %w", err)
		}
		return syncDocumentTask(ctx, uc.store, uc.ids, fact)
	})
}

func syncDocumentTask(ctx context.Context, store Store, ids IDGenerator, fact domain.DocumentFact) error {
	remind, err := domain.ReminderDay(fact.ExpiresOn)
	if err != nil {
		return err
	}
	task, err := store.GetDocumentTask(ctx, fact.DocumentID)
	withdraw := fact.Deleted || remind == ""
	if errors.Is(err, ErrNotFound) {
		if withdraw {
			return nil
		}
		return store.InsertTask(ctx, domain.Task{
			ID: ids.NewTaskID(), ApartmentID: fact.ApartmentID, Kind: domain.KindDocument,
			Status: domain.StatusOpen, Month: domain.MonthOf(remind), DueOn: remind, DocumentID: fact.DocumentID,
		})
	}
	if err != nil {
		return fmt.Errorf("load document task: %w", err)
	}
	if withdraw {
		if task.Status == domain.StatusOpen {
			return store.CloseTask(ctx, task.ID)
		}
		return nil
	}
	month := domain.MonthOf(remind)
	if task.Status == domain.StatusOpen && task.DueOn == remind && task.Month == month {
		return nil
	}
	if err := store.RescheduleDocumentTask(ctx, task.ID, month, remind); err != nil {
		return fmt.Errorf("reschedule document task: %w", err)
	}
	return nil
}
