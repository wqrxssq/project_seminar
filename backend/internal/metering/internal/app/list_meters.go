package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

// ListMeters returns the apartment meters after membership.Authorize.
type ListMeters struct {
	store      Store
	membership Membership
}

func NewListMeters(store Store, membership Membership) *ListMeters {
	return &ListMeters{store: store, membership: membership}
}

func (uc *ListMeters) Handle(ctx context.Context, rawUserID, rawApartmentID string) ([]domain.Meter, error) {
	apartmentID, _, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return nil, err
	}
	meters, err := uc.store.ListMeters(ctx, apartmentID)
	if err != nil {
		return nil, fmt.Errorf("list meters: %w", err)
	}
	return meters, nil
}
