package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

// CreateMeter registers a meter and records meter.registered.
type CreateMeter struct {
	store      Store
	membership Membership
	ids        IDGenerator
	tx         TxManager
	events     Events
}

func NewCreateMeter(store Store, membership Membership, ids IDGenerator, tx TxManager, events Events) *CreateMeter {
	return &CreateMeter{store: store, membership: membership, ids: ids, tx: tx, events: events}
}

func (uc *CreateMeter) Handle(ctx context.Context, rawUserID, rawApartmentID, kind, name string) (domain.Meter, error) {
	apartmentID, _, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return domain.Meter{}, err
	}
	parsed, err := domain.ParseKind(kind)
	if err != nil {
		return domain.Meter{}, err
	}
	meter, err := domain.NewMeter(uc.ids.NewMeterID(), apartmentID, parsed, name)
	if err != nil {
		return domain.Meter{}, err
	}
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.InsertMeter(ctx, meter); err != nil {
			return fmt.Errorf("insert meter: %w", err)
		}
		if err := uc.events.MeterRegistered(ctx, meter); err != nil {
			return fmt.Errorf("meter registered: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Meter{}, err
	}
	return meter, nil
}
