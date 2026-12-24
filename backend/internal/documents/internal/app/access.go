package app

import (
	"context"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

func authorize(ctx context.Context, membership Membership, rawUserID, rawApartmentID string) (domain.UserID, domain.ApartmentID, Access, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return "", "", Access{}, err
	}
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return "", "", Access{}, err
	}
	access, err := membership.Authorize(ctx, apartmentID, userID)
	if err != nil {
		return "", "", Access{}, err
	}
	return userID, apartmentID, access, nil
}
