package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

// CreateDocument reserves bytes and stores a hidden archive row.
type CreateDocument struct {
	store      Store
	membership Membership
	media      Media
	ids        IDGenerator
	tx         TxManager
}

func NewCreateDocument(store Store, membership Membership, media Media, ids IDGenerator, tx TxManager) *CreateDocument {
	return &CreateDocument{store: store, membership: membership, media: media, ids: ids, tx: tx}
}

func (uc *CreateDocument) Handle(
	ctx context.Context,
	rawUserID, rawApartmentID, title, rawType, rawVisibility, rawExpires, contentType string,
	byteSize int64,
) (WriteResult, error) {
	userID, apartmentID, access, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return WriteResult{}, err
	}
	title, err = domain.ParseTitle(title)
	if err != nil {
		return WriteResult{}, err
	}
	typ, err := domain.ParseType(rawType)
	if err != nil {
		return WriteResult{}, err
	}
	visibility, err := domain.ParseVisibility(rawVisibility)
	if err != nil {
		return WriteResult{}, err
	}
	expires, err := domain.ParseDate(rawExpires)
	if err != nil {
		return WriteResult{}, err
	}
	intent, err := domain.ParseFileIntent(contentType, byteSize)
	if err != nil {
		return WriteResult{}, err
	}
	reserved, err := uc.media.ReserveDocument(ctx, apartmentID, intent)
	if err != nil {
		return WriteResult{}, fmt.Errorf("%w: %w", domain.ErrMediaUnavailable, err)
	}
	doc, err := domain.NewAwaiting(
		uc.ids.NewDocumentID(), apartmentID, title, typ, visibility, expires,
		userID, access.Role, access.Generation, reserved.ObjectID,
	)
	if err != nil {
		return WriteResult{}, err
	}
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.Insert(ctx, doc); err != nil {
			return fmt.Errorf("insert document: %w", err)
		}
		return nil
	})
	if err != nil {
		return WriteResult{}, err
	}
	return WriteResult{Document: doc, Upload: reserved.Upload}, nil
}
