package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

// GetReading returns the committed reading of one month.
type GetReading struct {
	store      Store
	membership Membership
}

func NewGetReading(store Store, membership Membership) *GetReading {
	return &GetReading{store: store, membership: membership}
}

func (uc *GetReading) Handle(ctx context.Context, rawUserID, rawApartmentID, rawMeterID, rawMonth string) (domain.Reading, error) {
	apartmentID, _, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Reading{}, err
	}
	meter, err := loadMeter(ctx, uc.store, apartmentID, rawMeterID)
	if err != nil {
		return domain.Reading{}, err
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return domain.Reading{}, err
	}
	reading, err := uc.store.GetReading(ctx, meter.ID, month)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.Reading{}, domain.ErrReadingNotFound
		}
		return domain.Reading{}, fmt.Errorf("get reading: %w", err)
	}
	return reading, nil
}
