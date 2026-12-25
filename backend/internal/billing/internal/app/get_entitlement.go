package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// GetEntitlement returns the caller's plan. A missing or expired Premium row is base.
type GetEntitlement struct {
	store Store
	clock Clock
}

func NewGetEntitlement(store Store, clock Clock) *GetEntitlement {
	return &GetEntitlement{store: store, clock: clock}
}

func (uc *GetEntitlement) Handle(ctx context.Context, rawUserID string) (domain.Entitlement, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Entitlement{}, err
	}
	return loadEntitlement(ctx, uc.store, uc.clock, userID)
}

func loadEntitlement(ctx context.Context, store Store, clock Clock, userID domain.UserID) (domain.Entitlement, error) {
	rec, err := store.GetRecord(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return domain.Base(), nil
	}
	if err != nil {
		return domain.Entitlement{}, fmt.Errorf("load entitlement: %w", err)
	}
	now := clock.Now()
	if rec.Plan == domain.PlanPremium && !rec.Active(now) {
		if err := store.RevokePremium(ctx, userID); err != nil {
			return domain.Entitlement{}, fmt.Errorf("revoke expired premium: %w", err)
		}
		return domain.Base(), nil
	}
	return rec.Effective(now), nil
}
