package app

import (
	"context"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// ApartmentLimit reports the caller's apartment cap: 1 on base, 5 on Premium.
type ApartmentLimit struct {
	get *GetEntitlement
}

func NewApartmentLimit(store Store, clock Clock) *ApartmentLimit {
	return &ApartmentLimit{get: NewGetEntitlement(store, clock)}
}

func (uc *ApartmentLimit) Handle(ctx context.Context, rawUserID string) (int, error) {
	ent, err := uc.get.Handle(ctx, rawUserID)
	if err != nil {
		return 0, err
	}
	return ent.ApartmentLimit, nil
}

// HasPremium reports whether membership may add a second person to a side.
type HasPremium struct {
	get *GetEntitlement
}

func NewHasPremium(store Store, clock Clock) *HasPremium {
	return &HasPremium{get: NewGetEntitlement(store, clock)}
}

func (uc *HasPremium) Handle(ctx context.Context, rawUserID string) (bool, error) {
	ent, err := uc.get.Handle(ctx, rawUserID)
	if err != nil {
		return false, err
	}
	return ent.Plan == domain.PlanPremium, nil
}
