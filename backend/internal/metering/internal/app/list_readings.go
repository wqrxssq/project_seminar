package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

// ListReadings returns committed month rows of one meter.
type ListReadings struct {
	store      Store
	membership Membership
}

func NewListReadings(store Store, membership Membership) *ListReadings {
	return &ListReadings{store: store, membership: membership}
}

func (uc *ListReadings) Handle(ctx context.Context, rawUserID, rawApartmentID, rawMeterID string) ([]domain.Reading, error) {
	apartmentID, _, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return nil, err
	}
	meter, err := loadMeter(ctx, uc.store, apartmentID, rawMeterID)
	if err != nil {
		return nil, err
	}
	readings, err := uc.store.ListReadings(ctx, meter.ID)
	if err != nil {
		return nil, fmt.Errorf("list readings: %w", err)
	}
	return readings, nil
}
