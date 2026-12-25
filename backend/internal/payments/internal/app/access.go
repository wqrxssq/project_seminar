package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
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

func loadPayment(ctx context.Context, store Store, apartmentID domain.ApartmentID, month domain.Month) (domain.Payment, error) {
	got, err := store.GetPayment(ctx, apartmentID, month)
	if errors.Is(err, ErrNotFound) {
		return domain.Open(apartmentID, month), nil
	}
	if err != nil {
		return domain.Payment{}, fmt.Errorf("load payment: %w", err)
	}
	return got, nil
}
