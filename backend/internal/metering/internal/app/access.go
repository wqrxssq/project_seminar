package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

func authorize(ctx context.Context, membership Membership, rawUserID, rawApartmentID string) (domain.ApartmentID, domain.Role, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return "", "", err
	}
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return "", "", err
	}
	role, err := membership.Authorize(ctx, apartmentID, userID)
	if err != nil {
		return "", "", err
	}
	return apartmentID, role, nil
}

func loadMeter(ctx context.Context, store Store, apartmentID domain.ApartmentID, rawMeterID string) (domain.Meter, error) {
	meterID, err := domain.ParseMeterID(rawMeterID)
	if err != nil {
		return domain.Meter{}, err
	}
	meter, err := store.GetMeter(ctx, apartmentID, meterID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.Meter{}, domain.ErrMeterNotFound
		}
		return domain.Meter{}, fmt.Errorf("load meter: %w", err)
	}
	return meter, nil
}
