package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

// AuthorizeDownload is the NFR-7 check media asks before streaming bytes.
type AuthorizeDownload struct {
	store      Store
	membership Membership
}

func NewAuthorizeDownload(store Store, membership Membership) *AuthorizeDownload {
	return &AuthorizeDownload{store: store, membership: membership}
}

func (uc *AuthorizeDownload) Handle(ctx context.Context, rawUserID, rawObjectID string) error {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return err
	}
	objectID, err := domain.ParseObjectID(rawObjectID)
	if err != nil {
		return err
	}
	doc, err := uc.store.GetByObject(ctx, objectID)
	if errors.Is(err, ErrNotFound) {
		return domain.ErrDocumentNotFound
	}
	if err != nil {
		return fmt.Errorf("load document: %w", err)
	}
	access, err := uc.membership.Authorize(ctx, doc.ApartmentID, userID)
	if err != nil {
		return err
	}
	if !domain.Visible(doc, access.Role, access.Generation) {
		return domain.ErrNotMember
	}
	return nil
}
