package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// GetEntitlement returns the caller's plan. A missing row is the base plan.
type GetEntitlement struct {
	store Store
}

func NewGetEntitlement(store Store) *GetEntitlement {
	return &GetEntitlement{store: store}
}

func (uc *GetEntitlement) Handle(ctx context.Context, rawUserID string) (domain.Entitlement, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Entitlement{}, err
	}
	return loadEntitlement(ctx, uc.store, userID)
}

func loadEntitlement(ctx context.Context, store Store, userID domain.UserID) (domain.Entitlement, error) {
	plan, err := store.GetPlan(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return domain.Base(), nil
	}
	if err != nil {
		return domain.Entitlement{}, fmt.Errorf("load entitlement: %w", err)
	}
	ent, err := domain.EntitlementFor(plan)
	if err != nil {
		return domain.Entitlement{}, err
	}
	return ent, nil
}
