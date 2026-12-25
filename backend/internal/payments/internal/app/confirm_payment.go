package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

// ConfirmPayment lets the landlord side close a month, with or without a receipt.
type ConfirmPayment struct {
	store      Store
	membership Membership
	tx         TxManager
	events     Events
	clock      Clock
}

func NewConfirmPayment(store Store, membership Membership, tx TxManager, events Events, clock Clock) *ConfirmPayment {
	return &ConfirmPayment{store: store, membership: membership, tx: tx, events: events, clock: clock}
}

func (uc *ConfirmPayment) Handle(ctx context.Context, rawUserID, rawApartmentID, rawMonth string) (domain.Payment, error) {
	apartmentID, role, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Payment{}, err
	}
	if !domain.LandlordSide(role) {
		return domain.Payment{}, domain.ErrCannotConfirm
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.Payment{}, err
	}
	return settle(ctx, uc.store, uc.tx, uc.events, uc.clock, apartmentID, month)
}

func settle(
	ctx context.Context,
	store Store,
	tx TxManager,
	events Events,
	clock Clock,
	apartmentID domain.ApartmentID,
	month domain.Month,
) (domain.Payment, error) {
	var closed domain.Payment
	err := tx.WithinTx(ctx, func(ctx context.Context) error {
		current, err := loadPayment(ctx, store, apartmentID, month)
		if err != nil {
			return err
		}
		if current.Status == domain.StatusConfirmed {
			closed = current
			return nil
		}
		closed = current.Confirm(clock.Now())
		if err := store.UpsertPayment(ctx, closed); err != nil {
			return fmt.Errorf("confirm payment: %w", err)
		}
		if err := events.PaymentSettled(ctx, closed); err != nil {
			return fmt.Errorf("payment settled: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Payment{}, err
	}
	return closed, nil
}
