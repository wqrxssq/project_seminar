package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// ListActiveApartmentIDs returns every active apartment id for calendar sweep.
type ListActiveApartmentIDs struct {
	store Store
}

func NewListActiveApartmentIDs(store Store) *ListActiveApartmentIDs {
	return &ListActiveApartmentIDs{store: store}
}

func (uc *ListActiveApartmentIDs) Handle(ctx context.Context) ([]domain.ApartmentID, error) {
	ids, err := uc.store.ListActiveIDs(ctx)
	if err != nil {
		return nil, fmt.Errorf("list active apartments: %w", err)
	}
	return ids, nil
}
