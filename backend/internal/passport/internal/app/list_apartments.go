package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// ListApartments returns passports the caller belongs to, finishing any leftover provisioning.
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
	out := make([]domain.View, 0, len(links))
	for _, link := range links {
		apt, err := uc.store.Get(ctx, link.ApartmentID)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("load apartment: %w", err)
		}
		apt, err = finishActive(ctx, uc.store, apt)
		if err != nil {
			return nil, err
		}
		members, err := uc.membership.ListMembers(ctx, apt.ID)
		if err != nil {
			return nil, fmt.Errorf("list members: %w", err)
		}
		rooms, appliances, err := loadInventory(ctx, uc.store, apt.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.View{
			Apartment:  apt,
			Role:       link.Role,
			Members:    members,
			Rooms:      rooms,
			Appliances: appliances,
		})
	}
	return out, nil
}
