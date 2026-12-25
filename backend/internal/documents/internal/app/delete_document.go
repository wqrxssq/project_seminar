package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

// DeleteDocument hides a file and withdraws its calendar reminder.
type DeleteDocument struct {
	store      Store
	membership Membership
	tx         TxManager
	events     Events
}

func NewDeleteDocument(store Store, membership Membership, tx TxManager, events Events) *DeleteDocument {
	return &DeleteDocument{store: store, membership: membership, tx: tx, events: events}
}

func (uc *DeleteDocument) Handle(ctx context.Context, rawUserID, rawApartmentID, rawDocumentID string) error {
	userID, apartmentID, access, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return err
	}
	documentID, err := domain.ParseDocumentID(rawDocumentID)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		doc, err := uc.store.Get(ctx, apartmentID, documentID)
		if errors.Is(err, ErrNotFound) {
			return domain.ErrDocumentNotFound
		}
		if err != nil {
			return fmt.Errorf("load document: %w", err)
		}
		if doc.Deleted {
			return domain.ErrDocumentNotFound
		}
		if doc.Status == domain.StatusAvailable && !domain.Visible(doc, access.Role, access.Generation) {
			return domain.ErrDocumentNotFound
		}
		if doc.Status != domain.StatusAvailable && doc.AuthorUserID != userID && !domain.LandlordSide(access.Role) {
			return domain.ErrDocumentNotFound
		}
		if !domain.CanDelete(doc, userID, access.Role) {
			return domain.ErrCannotDelete
		}
		if err := uc.store.MarkDeleted(ctx, apartmentID, documentID); err != nil {
			return fmt.Errorf("delete document: %w", err)
		}
		doc.Deleted = true
		if err := uc.events.DocumentDated(ctx, doc); err != nil {
			return fmt.Errorf("document dated: %w", err)
		}
		return nil
	})
}
