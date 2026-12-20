package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// ListApartments returns active passports the caller belongs to.
type ListApartments struct {
	store      Store
	membership Membership
}

func NewListApartments(store Store, membership Membership) *ListApartments {
	return &ListApartments{store: store, membership: membership}
}

func (uc *ListApartments) Handle(ctx context.Context, rawUserID string) ([]domain.View, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return nil, err
	}
	links, err := uc.membership.ListUserApartments(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list memberships: %w", err)
	}
	ids := make([]domain.ApartmentID, 0, len(links))
	roleByID := make(map[domain.ApartmentID]domain.Role, len(links))
	for _, link := range links {
		ids = append(ids, link.ApartmentID)
		roleByID[link.ApartmentID] = link.Role
	}
	apts, err := uc.store.ListActiveByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list apartments: %w", err)
	}
	out := make([]domain.View, 0, len(apts))
	for _, apt := range apts {
		members, err := uc.membership.ListMembers(ctx, apt.ID)
		if err != nil {
			return nil, fmt.Errorf("list members: %w", err)
		}
		out = append(out, domain.View{Apartment: apt, Role: roleByID[apt.ID], Members: members})
	}
	return out, nil
}
