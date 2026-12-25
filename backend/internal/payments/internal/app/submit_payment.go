package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

// SubmitPayment closes a one-sided month. Two sides close through confirmation.
type SubmitPayment struct {
	store      Store
	membership Membership
	tx         TxManager
	events     Events
	clock      Clock
}

func NewSubmitPayment(store Store, membership Membership, tx TxManager, events Events, clock Clock) *SubmitPayment {
	return &SubmitPayment{store: store, membership: membership, tx: tx, events: events, clock: clock}
}

func (uc *SubmitPayment) Handle(ctx context.Context, rawUserID, rawApartmentID, rawMonth string) (domain.Payment, error) {
	apartmentID, _, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Payment{}, err
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.Payment{}, err
	}
	members, err := uc.membership.ListMembers(ctx, apartmentID)
	if err != nil {
		return domain.Payment{}, fmt.Errorf("list members: %w", err)
	}
	if domain.TwoSides(members) {
		return domain.Payment{}, domain.ErrTwoSides
	}
	return settle(ctx, uc.store, uc.tx, uc.events, uc.clock, apartmentID, month)
}
