package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/documents/internal/domain"
)

// ListDocuments returns committed files the caller may see.
type ListDocuments struct {
	store      Store
	membership Membership
}

func NewListDocuments(store Store, membership Membership) *ListDocuments {
	return &ListDocuments{store: store, membership: membership}
}

func (uc *ListDocuments) Handle(ctx context.Context, rawUserID, rawApartmentID string) ([]domain.Document, error) {
	_, apartmentID, access, err := authorize(ctx, uc.membership, rawUserID, rawApartmentID)
	if err != nil {
		return nil, err
	}
	rows, err := uc.store.ListAvailable(ctx, apartmentID)
	if err != nil {
		return nil, fmt.Errorf("list documents: %w", err)
	}
	out := make([]domain.Document, 0, len(rows))
	for i := range rows {
		if domain.Visible(rows[i], access.Role, access.Generation) {
			out = append(out, rows[i])
		}
	}
	return out, nil
}
