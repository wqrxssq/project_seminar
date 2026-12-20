package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// GetApartment returns the passport only after membership.Authorize succeeds.
type GetApartment struct {
	store      Store
	membership Membership
}

func NewGetApartment(store Store, membership Membership) *GetApartment {
	return &GetApartment{store: store, membership: membership}
}

func (uc *GetApartment) Handle(ctx context.Context, rawUserID, rawApartmentID string) (domain.View, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.View{}, err
	}
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return domain.View{}, err
	}

	apt, err := uc.store.Get(ctx, apartmentID)
	if errors.Is(err, ErrNotFound) {
		return domain.View{}, domain.ErrApartmentNotFound
	}
	if err != nil {
		return domain.View{}, fmt.Errorf("load apartment: %w", err)
	}

	role, err := uc.membership.Authorize(ctx, apartmentID, userID)
	if err != nil {
		return domain.View{}, err
	}
	apt, err = finishActive(ctx, uc.store, apt)
	if err != nil {
		return domain.View{}, err
	}
	members, err := uc.membership.ListMembers(ctx, apartmentID)
	if err != nil {
		return domain.View{}, fmt.Errorf("list members: %w", err)
	}
	rooms, appliances, err := loadInventory(ctx, uc.store, apt.ID)
	if err != nil {
		return domain.View{}, err
	}
	return domain.View{Apartment: apt, Role: role, Members: members, Rooms: rooms, Appliances: appliances}, nil
}
