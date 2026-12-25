package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// ReplaceAppliance rewrites the stored appliance and records appliance.replaced.
// PATCH remains an edit and does not emit that fact.
type ReplaceAppliance struct {
	store      Store
	membership Membership
	tx         TxManager
	events     Events
}

func NewReplaceAppliance(store Store, membership Membership, tx TxManager, events Events) *ReplaceAppliance {
	return &ReplaceAppliance{store: store, membership: membership, tx: tx, events: events}
}

func (uc *ReplaceAppliance) Handle(ctx context.Context, rawUserID, rawApartmentID, rawApplianceID, name, rawRoomID string) (domain.Appliance, error) {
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
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpdateAppliance(ctx, updated); err != nil {
			return fmt.Errorf("replace appliance: %w", err)
		}
		if err := uc.events.ApplianceReplaced(ctx, updated); err != nil {
			return fmt.Errorf("appliance replaced: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Appliance{}, err
	}
	return updated, nil
}
