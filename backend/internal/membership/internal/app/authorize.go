package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// Authorize returns the caller's membership or domain.ErrNotMember.
type Authorize struct {
	store Store
}

func NewAuthorize(store Store) *Authorize {
	return &Authorize{store: store}
}

func (uc *Authorize) Handle(ctx context.Context, rawApartmentID, rawUserID string) (domain.Membership, error) {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return domain.Membership{}, err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Membership{}, err
	}
	got, err := uc.store.GetMembership(ctx, apartmentID, userID)
	if errors.Is(err, ErrNotFound) {
		return domain.Membership{}, domain.ErrNotMember
	}
	if err != nil {
		return domain.Membership{}, fmt.Errorf("authorize: %w", err)
	}
	return got, nil
}
