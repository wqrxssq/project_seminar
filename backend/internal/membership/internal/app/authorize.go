package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// Authorization is the caller's membership plus the tenant occupancy generation.
type Authorization struct {
	domain.Membership
	TenantGeneration int
}

// Authorize returns the caller's membership or domain.ErrNotMember.
type Authorize struct {
	store Store
}

func NewAuthorize(store Store) *Authorize {
	return &Authorize{store: store}
}

func (uc *Authorize) Handle(ctx context.Context, rawApartmentID, rawUserID string) (Authorization, error) {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return Authorization{}, err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return Authorization{}, err
	}
	got, err := uc.store.GetMembership(ctx, apartmentID, userID)
	if errors.Is(err, ErrNotFound) {
		return Authorization{}, domain.ErrNotMember
	}
	if err != nil {
		return Authorization{}, fmt.Errorf("authorize: %w", err)
	}
	generation, err := uc.store.GetTenantGeneration(ctx, apartmentID)
	if err != nil {
		return Authorization{}, fmt.Errorf("tenant generation: %w", err)
	}
	return Authorization{Membership: got, TenantGeneration: generation}, nil
}
