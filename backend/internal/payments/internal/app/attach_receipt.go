package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/payments/internal/domain"
)

// AttachReceipt reserves a receipt. The month stays open until confirmation
// when two sides exist. Any current member may attach.
type AttachReceipt struct {
	store      Store
	membership Membership
	media      Media
	tx         TxManager
}

func NewAttachReceipt(store Store, membership Membership, media Media, tx TxManager) *AttachReceipt {
	return &AttachReceipt{store: store, membership: membership, media: media, tx: tx}
}

func (uc *AttachReceipt) Handle(ctx context.Context, rawUserID, rawApartmentID, rawMonth, contentType string, byteSize int64) (WriteResult, error) {
	apartmentID, _, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return WriteResult{}, err
	}
	month, err := domain.ParseMonth(rawMonth)
	if err != nil {
		return WriteResult{}, err
	}
	intent, err := domain.ParseFileIntent(contentType, byteSize)
	if err != nil {
		return WriteResult{}, err
	}
	reserved, err := uc.media.ReserveReceipt(ctx, apartmentID, intent)
	if err != nil {
		return WriteResult{}, fmt.Errorf("%w: %w", domain.ErrMediaUnavailable, err)
	}
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.UpsertUpload(ctx, apartmentID, month, reserved.ObjectID); err != nil {
			return fmt.Errorf("upsert receipt upload: %w", err)
		}
		return nil
	})
	if err != nil {
		return WriteResult{}, err
	}
	return WriteResult{Status: "awaiting_upload", Upload: reserved.Upload}, nil
}
