package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// ListUserApartments returns every apartment the caller belongs to.
type ListUserApartments struct {
	store Store
}

func NewListUserApartments(store Store) *ListUserApartments {
	return &ListUserApartments{store: store}
}

func (uc *ListUserApartments) Handle(ctx context.Context, rawUserID string) ([]domain.Membership, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return nil, err
	}
	rows, err := uc.store.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list user apartments: %w", err)
	}
	return rows, nil
}
