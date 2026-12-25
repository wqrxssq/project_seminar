package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

// ListHistory returns the Premium feed. Writes still happen on base.
type ListHistory struct {
	store      Store
	membership Membership
	premium    Premium
}

func NewListHistory(store Store, membership Membership, premium Premium) *ListHistory {
	return &ListHistory{store: store, membership: membership, premium: premium}
}

func (uc *ListHistory) Handle(ctx context.Context, rawUserID, rawApartmentID string) ([]domain.Entry, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return nil, err
	}
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return nil, err
	}
	if _, err := uc.membership.Authorize(ctx, apartmentID, userID); err != nil {
		return nil, err
	}
	ok, err := apartmentPremium(ctx, uc.premium, uc.membership, apartmentID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrPremiumRequired
	}
	rows, err := uc.store.List(ctx, apartmentID)
	if err != nil {
		return nil, fmt.Errorf("list history: %w", err)
	}
	return rows, nil
}

func apartmentPremium(
	ctx context.Context,
	premium Premium,
	membership Membership,
	apartmentID domain.ApartmentID,
	caller domain.UserID,
) (bool, error) {
	ok, err := premium.HasPremium(ctx, caller)
	if err != nil {
		return false, fmt.Errorf("premium: %w", err)
	}
	if ok {
		return true, nil
	}
	members, err := membership.ListMembers(ctx, apartmentID)
	if err != nil {
		return false, fmt.Errorf("list members: %w", err)
	}
	for _, member := range members {
		if member.UserID == caller || !domain.LandlordSide(member.Role) {
			continue
		}
		ok, err := premium.HasPremium(ctx, member.UserID)
		if err != nil {
			return false, fmt.Errorf("premium: %w", err)
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}
