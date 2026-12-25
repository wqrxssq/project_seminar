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

// TenantGeneration returns the current tenant-side occupancy for calendar.
func (uc *ListMembers) TenantGeneration(ctx context.Context, rawApartmentID string) (int, error) {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return 0, err
	}
	generation, err := uc.store.GetTenantGeneration(ctx, apartmentID)
	if err != nil {
		return 0, fmt.Errorf("tenant generation: %w", err)
	}
	return generation, nil
}
