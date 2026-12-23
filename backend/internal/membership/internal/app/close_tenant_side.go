package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// CloseTenantSide revokes every tenant membership and bumps tenant generation.
type CloseTenantSide struct {
	store Store
	tx    TxManager
}

func NewCloseTenantSide(store Store, tx TxManager) *CloseTenantSide {
	return &CloseTenantSide{store: store, tx: tx}
}

func (uc *CloseTenantSide) Handle(ctx context.Context, rawApartmentID, rawUserID string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return err
	}

	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.LockApartment(ctx, apartmentID); err != nil {
			return fmt.Errorf("lock apartment: %w", err)
		}
		caller, err := uc.store.GetMembership(ctx, apartmentID, userID)
		if errors.Is(err, ErrNotFound) {
			return domain.ErrNotMember
		}
		if err != nil {
			return fmt.Errorf("load caller: %w", err)
		}
		if err := caller.CloseTenantSideError(); err != nil {
			return err
		}
		held, err := uc.store.CountBySide(ctx, apartmentID, domain.SideTenant)
		if err != nil {
			return fmt.Errorf("count tenant side: %w", err)
		}
		// Old tenant links would let a departed person reopen the apartment.
		if err := uc.store.DeleteInvitesBySide(ctx, apartmentID, domain.SideTenant); err != nil {
			return fmt.Errorf("delete tenant invites: %w", err)
		}
		if held == 0 {
			return nil
		}
		if err := uc.store.DeleteSideMemberships(ctx, apartmentID, domain.SideTenant); err != nil {
			return fmt.Errorf("delete tenant memberships: %w", err)
		}
		if err := uc.store.BumpTenantGeneration(ctx, apartmentID); err != nil {
			return fmt.Errorf("bump tenant generation: %w", err)
		}
		return nil
	})
}
