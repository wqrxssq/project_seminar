package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// CreateAppliance stores an appliance on a room or on the apartment.
type CreateAppliance struct {
	store      Store
	membership Membership
	ids        IDGenerator
}

func NewCreateAppliance(store Store, membership Membership, ids IDGenerator) *CreateAppliance {
	return &CreateAppliance{store: store, membership: membership, ids: ids}
}

func (uc *CreateAppliance) Handle(ctx context.Context, rawUserID, rawApartmentID, name, rawRoomID string) (domain.Appliance, error) {
	apt, err := authorizeApartment(ctx, uc.store, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Appliance{}, err
	}
	room, err := optionalRoom(ctx, uc.store, apt.ID, rawRoomID)
	if err != nil {
		return domain.Appliance{}, err
	}
	appliance, err := domain.NewAppliance(uc.ids.NewApplianceID(), apt.ID, name, room)
	if err != nil {
		return domain.Appliance{}, err
	}
	if err := uc.store.InsertAppliance(ctx, appliance); err != nil {
		return domain.Appliance{}, fmt.Errorf("insert appliance: %w", err)
	}
	return appliance, nil
}
