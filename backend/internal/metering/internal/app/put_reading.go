package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/metering/internal/domain"
)

// WriteResult is the PUT response: committed now, or waiting for photo bytes.
type WriteResult struct {
	Reading domain.Reading
	Upload  *PresignedUpload
}

// PutReading upserts the month. A photo stays awaiting until object.committed.
type PutReading struct {
	store      Store
	membership Membership
	media      Media
	tx         TxManager
	events     Events
}

func NewPutReading(store Store, membership Membership, media Media, tx TxManager, events Events) *PutReading {
	return &PutReading{store: store, membership: membership, media: media, tx: tx, events: events}
}

func (uc *PutReading) Handle(
	ctx context.Context,
	rawUserID, rawApartmentID, rawMeterID, rawMonth string,
	value float64,
	readOn string,
	photo *domain.PhotoIntent,
) (WriteResult, error) {
	apartmentID, role, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return WriteResult{}, err
	}
	members, err := uc.membership.ListMembers(ctx, apartmentID)
	if err != nil {
		return WriteResult{}, fmt.Errorf("list members: %w", err)
	}
	if !domain.CanSubmit(role, members) {
		return WriteResult{}, domain.ErrCannotSubmit
	}
	meter, err := loadMeter(ctx, uc.store, apartmentID, rawMeterID)
	if err != nil {
		return WriteResult{}, err
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return WriteResult{}, err
	}
	value, err = domain.ParseValue(value)
	if err != nil {
		return WriteResult{}, err
	}
	readOn, err = domain.ParseReadOn(readOn)
	if err != nil {
		return WriteResult{}, err
	}

	if photo == nil {
		reading, err := domain.NewCommitted(meter.ID, month, value, readOn, "")
		if err != nil {
			return WriteResult{}, err
		}
		err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
			if err := uc.store.UpsertReading(ctx, reading); err != nil {
				return fmt.Errorf("upsert reading: %w", err)
			}
			if err := uc.store.DeleteUpload(ctx, meter.ID, month); err != nil {
				return fmt.Errorf("drop pending upload: %w", err)
			}
			if err := uc.events.ReadingCommitted(ctx, apartmentID, reading); err != nil {
				return fmt.Errorf("reading committed: %w", err)
			}
			return nil
		})
		if err != nil {
			return WriteResult{}, err
		}
		return WriteResult{Reading: reading}, nil
	}

	intent, err := domain.ParsePhotoIntent(photo.ContentType, photo.ByteSize)
	if err != nil {
		return WriteResult{}, err
	}
	reserved, err := uc.media.ReservePhoto(ctx, apartmentID, intent)
	if err != nil {
		return WriteResult{}, fmt.Errorf("%w: %w", domain.ErrMediaUnavailable, err)
	}
	awaiting, err := domain.NewAwaiting(meter.ID, month, value, readOn, reserved.ObjectID)
	if err != nil {
		return WriteResult{}, err
	}
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpsertUpload(ctx, awaiting); err != nil {
			return fmt.Errorf("upsert upload: %w", err)
		}
		return nil
	})
	if err != nil {
		return WriteResult{}, err
	}
	upload := reserved.Upload
	return WriteResult{Reading: awaiting, Upload: &upload}, nil
}
