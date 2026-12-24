package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/media/internal/domain"
)

const (
	// EventObjectCommitted tells the reserving domain the bytes passed the check.
	EventObjectCommitted = "object.committed"
	// EventObjectRejected tells the reserving domain the bytes failed the check.
	EventObjectRejected = "object.rejected"
)

// CompleteObject checks uploaded bytes and records committed or rejected.
type CompleteObject struct {
	store      Store
	membership Membership
	blobs      Blobs
	tx         TxManager
	events     Events
}

func NewCompleteObject(store Store, membership Membership, blobs Blobs, tx TxManager, events Events) *CompleteObject {
	return &CompleteObject{store: store, membership: membership, blobs: blobs, tx: tx, events: events}
}

func (uc *CompleteObject) Handle(ctx context.Context, rawUserID, rawObjectID string) (domain.Object, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Object{}, err
	}
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return domain.Object{}, err
	}
	obj, err := uc.store.Get(ctx, objectID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return domain.Object{}, domain.ErrObjectNotFound
		}
		return domain.Object{}, fmt.Errorf("load object: %w", err)
	}
	if err := uc.membership.Authorize(ctx, obj.ApartmentID, userID); err != nil {
		return domain.Object{}, err
	}
	if obj.Status == domain.StatusCommitted() || obj.Status == domain.StatusRejected() {
		return obj, nil
	}
	if obj.Status != domain.StatusReserved() {
		return domain.Object{}, domain.ErrNotReserved
	}

	body, err := uc.blobs.Get(ctx, obj.Key)
	var checkErr error
	var size int64
	var sum string
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			checkErr = fmt.Errorf("%w: uploaded bytes are missing", domain.ErrSizeMismatch)
		} else {
			return domain.Object{}, fmt.Errorf("read object: %w", err)
		}
	} else {
		size, sum, checkErr = domain.CheckBytes(obj, body)
	}
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if checkErr != nil {
			obj.Status = domain.StatusRejected()
			obj.RejectReason = checkErr.Error()
			if err := uc.store.MarkRejected(ctx, obj.ID, obj.RejectReason); err != nil {
				return fmt.Errorf("mark rejected: %w", err)
			}
			if err := uc.events.ObjectRejected(ctx, obj); err != nil {
				return fmt.Errorf("object rejected: %w", err)
			}
			return nil
		}
		obj.Status = domain.StatusCommitted()
		obj.ActualSize = size
		obj.SHA256 = sum
		if err := uc.store.MarkCommitted(ctx, obj.ID, size, sum); err != nil {
			return fmt.Errorf("mark committed: %w", err)
		}
		if err := uc.events.ObjectCommitted(ctx, obj); err != nil {
			return fmt.Errorf("object committed: %w", err)
		}
		return nil
	})
	if err != nil {
		return domain.Object{}, err
	}
	return obj, nil
}
