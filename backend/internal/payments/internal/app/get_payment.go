package app

import (
	"context"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

// GetPayment returns the month marker. A missing row is still open.
type GetPayment struct {
	store      Store
	membership Membership
}

func NewGetPayment(store Store, membership Membership) *GetPayment {
	return &GetPayment{store: store, membership: membership}
}

func (uc *GetPayment) Handle(ctx context.Context, rawUserID, rawApartmentID, rawMonth string) (domain.Payment, error) {
	apartmentID, _, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Payment{}, err
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.Payment{}, err
	}
	return loadPayment(ctx, uc.store, apartmentID, month)
}
