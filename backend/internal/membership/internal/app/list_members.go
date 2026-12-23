package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// ListMembers returns the current members of one apartment.
type ListMembers struct {
	store Store
}

func NewListMembers(store Store) *ListMembers {
	return &ListMembers{store: store}
}

func (uc *ListMembers) Handle(ctx context.Context, rawApartmentID string) ([]domain.Membership, error) {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return nil, err
	}
	rows, err := uc.store.ListByApartment(ctx, apartmentID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	return rows, nil
}
