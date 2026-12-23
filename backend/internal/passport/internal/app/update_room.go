package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// UpdateRoom renames a room of an apartment the caller belongs to.
type UpdateRoom struct {
	store      Store
	membership Membership
}

func NewUpdateRoom(store Store, membership Membership) *UpdateRoom {
	return &UpdateRoom{store: store, membership: membership}
}

func (uc *UpdateRoom) Handle(ctx context.Context, rawUserID, rawApartmentID, rawRoomID, name string) (domain.Room, error) {
	apt, err := authorizeApartment(ctx, uc.store, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Room{}, err
	}
	room, err := loadRoom(ctx, uc.store, apt.ID, rawRoomID)
	if err != nil {
		return domain.Room{}, err
	}
	renamed, err := room.Rename(name)
	if err != nil {
		return domain.Room{}, err
	}
	if err := uc.store.UpdateRoom(ctx, renamed); err != nil {
		return domain.Room{}, fmt.Errorf("update room: %w", err)
	}
	return renamed, nil
}
