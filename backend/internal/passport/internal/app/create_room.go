package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// CreateRoom adds a named room after membership.Authorize succeeds.
type CreateRoom struct {
	store      Store
	membership Membership
	ids        IDGenerator
}

func NewCreateRoom(store Store, membership Membership, ids IDGenerator) *CreateRoom {
	return &CreateRoom{store: store, membership: membership, ids: ids}
}

func (uc *CreateRoom) Handle(ctx context.Context, rawUserID, rawApartmentID, name string) (domain.Room, error) {
	apt, err := authorizeApartment(ctx, uc.store, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Room{}, err
	}
	room, err := domain.NewRoom(uc.ids.NewRoomID(), apt.ID, name)
	if err != nil {
		return domain.Room{}, err
	}
	if err := uc.store.InsertRoom(ctx, room); err != nil {
		return domain.Room{}, fmt.Errorf("insert room: %w", err)
	}
	return room, nil
}
