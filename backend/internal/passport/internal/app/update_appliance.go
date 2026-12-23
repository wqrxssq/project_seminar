package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// UpdateAppliance edits the name and room binding of an appliance.
type UpdateAppliance struct {
	store      Store
	membership Membership
}

func NewUpdateAppliance(store Store, membership Membership) *UpdateAppliance {
	return &UpdateAppliance{store: store, membership: membership}
}

func (uc *UpdateAppliance) Handle(ctx context.Context, rawUserID, rawApartmentID, rawApplianceID, name, rawRoomID string) (domain.Appliance, error) {
	apt, err := authorizeApartment(ctx, uc.store, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Appliance{}, err
	}
	applianceID, err := domain.ParseApplianceID(rawApplianceID)
	if err != nil {
		return domain.Appliance{}, err
	}
	current, err := uc.store.GetAppliance(ctx, apt.ID, applianceID)
	if errors.Is(err, ErrNotFound) {
		return domain.Appliance{}, domain.ErrApplianceNotFound
	}
	if err != nil {
		return domain.Appliance{}, fmt.Errorf("load appliance: %w", err)
	}
	room, err := optionalRoom(ctx, uc.store, apt.ID, rawRoomID)
	if err != nil {
		return domain.Appliance{}, err
	}
	updated, err := current.Rewrite(name, room)
	if err != nil {
		return domain.Appliance{}, err
	}
	if err := uc.store.UpdateAppliance(ctx, updated); err != nil {
		return domain.Appliance{}, fmt.Errorf("update appliance: %w", err)
	}
	return updated, nil
}
