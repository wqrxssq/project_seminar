package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

// CommitFile applies object.committed or object.rejected to a pending document.
type CommitFile struct {
	store  Store
	tx     TxManager
	events Events
}

func NewCommitFile(store Store, tx TxManager, events Events) *CommitFile {
	return &CommitFile{store: store, tx: tx, events: events}
}

// HandleCommitted makes the document visible and emits document.dated.
func (uc *CommitFile) HandleCommitted(ctx context.Context, rawObjectID string) error {
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		doc, err := uc.store.GetByObject(ctx, objectID)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil
			}
			return fmt.Errorf("load pending document: %w", err)
		}
		if doc.Deleted || doc.Status == domain.StatusAvailable {
			return nil
		}
		if err := uc.store.MarkAvailable(ctx, objectID); err != nil {
			return fmt.Errorf("commit document: %w", err)
		}
		doc.Status = domain.StatusAvailable
		if err := uc.events.DocumentDated(ctx, doc); err != nil {
			return fmt.Errorf("document dated: %w", err)
		}
		return nil
	})
}

// HandleRejected drops a document that never received valid bytes.
func (uc *CommitFile) HandleRejected(ctx context.Context, rawObjectID string) error {
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return err
	}
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.DeleteByObject(ctx, objectID); err != nil {
			return fmt.Errorf("drop rejected document: %w", err)
		}
		return nil
	})
}
