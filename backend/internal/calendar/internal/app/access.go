package app

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/calendar/internal/domain"
)

func authorize(
	ctx context.Context,
	membership Membership,
	apartments Apartments,
	rawUserID, rawApartmentID string,
) (domain.ApartmentID, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return "", err
	}
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return "", err
	}
	if _, err := membership.Authorize(ctx, apartmentID, userID); err != nil {
		if errors.Is(err, domain.ErrNotMember) {
			if lookErr := apartments.Lookup(ctx, userID, apartmentID); errors.Is(lookErr, domain.ErrApartmentNotFound) {
				return "", domain.ErrApartmentNotFound
			}
			return "", domain.ErrNotMember
		}
		return "", err
	}
	return apartmentID, nil
}
