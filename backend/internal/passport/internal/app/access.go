package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

func authorizeApartment(
	ctx context.Context,
	store Store,
	membership Membership,
	rawUserID, rawApartmentID string,
) (domain.Apartment, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Apartment{}, err
	}
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return domain.Apartment{}, err
	}

	apt, err := store.Get(ctx, apartmentID)
	if errors.Is(err, ErrNotFound) {
		return domain.Apartment{}, domain.ErrApartmentNotFound
	}
	if err != nil {
		return domain.Apartment{}, fmt.Errorf("load apartment: %w", err)
	}

	if _, err := membership.Authorize(ctx, apartmentID, userID); err != nil {
		return domain.Apartment{}, err
	}
	return finishActive(ctx, store, apt)
}

func loadInventory(ctx context.Context, store Store, apartmentID domain.ApartmentID) ([]domain.Room, []domain.Appliance, error) {
	rooms, err := store.ListRooms(ctx, apartmentID)
	if err != nil {
		return nil, nil, fmt.Errorf("list rooms: %w", err)
	}
	appliances, err := store.ListAppliances(ctx, apartmentID)
	if err != nil {
		return nil, nil, fmt.Errorf("list appliances: %w", err)
	}
	return rooms, appliances, nil
}

func loadRoom(ctx context.Context, store Store, apartmentID domain.ApartmentID, rawRoomID string) (domain.Room, error) {
	roomID, err := domain.ParseRoomID(rawRoomID)
	if err != nil {
		return domain.Room{}, err
	}
	room, err := store.GetRoom(ctx, apartmentID, roomID)
	if errors.Is(err, ErrNotFound) {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	if err != nil {
		return domain.Room{}, fmt.Errorf("load room: %w", err)
	}
	return room, nil
}

func optionalRoom(ctx context.Context, store Store, apartmentID domain.ApartmentID, rawRoomID string) (*domain.Room, error) {
	if rawRoomID == "" {
		return nil, nil //nolint:nilnil // empty room_id keeps the appliance on the apartment
	}
	room, err := loadRoom(ctx, store, apartmentID, rawRoomID)
	if err != nil {
		return nil, err
	}
	return &room, nil
}
