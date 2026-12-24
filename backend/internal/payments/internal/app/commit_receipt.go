package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

// CommitReceipt applies object.committed or object.rejected to a pending receipt.
type CommitReceipt struct {
	store Store
	tx    TxManager
}

func NewCommitReceipt(store Store, tx TxManager) *CommitReceipt {
	return &CommitReceipt{store: store, tx: tx}
}

// HandleCommitted makes the receipt visible. Confirmation is a separate fact.
func (uc *CommitReceipt) HandleCommitted(ctx context.Context, rawObjectID string) error {
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		pending, err := uc.store.GetUploadByObject(ctx, objectID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil
			}
			return fmt.Errorf("load pending receipt: %w", err)
		}
		current, err := loadPayment(ctx, uc.store, pending.ApartmentID, pending.Month)
		if err != nil {
			return err
		}
		if err := uc.store.UpsertPayment(ctx, current.AttachReceipt(objectID)); err != nil {
			return fmt.Errorf("attach receipt: %w", err)
		}
		if err := uc.store.DeleteUploadByObject(ctx, objectID); err != nil {
			return fmt.Errorf("drop pending receipt: %w", err)
		}
		return nil
	})
}

// HandleRejected drops the pending upload and leaves the current month row.
func (uc *CommitReceipt) HandleRejected(ctx context.Context, rawObjectID string) error {
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.DeleteUploadByObject(ctx, objectID); err != nil {
			return fmt.Errorf("drop rejected receipt: %w", err)
		}
		return nil
	})
}
