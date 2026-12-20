package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// ClaimOwner takes a limit slot and makes the caller the only owner of their side.
type ClaimOwner struct {
	store Store
	tx    TxManager
}

func NewClaimOwner(store Store, tx TxManager) *ClaimOwner {
	return &ClaimOwner{store: store, tx: tx}
}

// Handle is idempotent for the same apartment, user, and role.
func (uc *ClaimOwner) Handle(ctx context.Context, rawApartmentID, rawUserID, rawRole string, limit int) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return err
	}
	role, err := domain.ParseRole(rawRole)
	if err != nil {
		return err
	}
	owner, err := domain.NewOwner(apartmentID, userID, role)
	if err != nil {
		return err
	}
	if limit < 1 {
		return domain.ErrInvalidLimit
	}

	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.store.LockUser(ctx, userID); err != nil {
			return fmt.Errorf("lock user slot: %w", err)
		}
		existing, err := uc.store.GetMembership(ctx, apartmentID, userID)
		if err == nil {
			if existing.SameClaim(role) {
				return nil
			}
			return domain.ErrAlreadyMember
		}
		if !errors.Is(err, ErrNotFound) {
			return fmt.Errorf("load membership: %w", err)
		}
		held, err := uc.store.CountByUser(ctx, userID)
		if err != nil {
			return fmt.Errorf("count apartments: %w", err)
		}
		if err := domain.CheckLimit(held, limit); err != nil {
			return err
		}
		if err := uc.store.InsertSide(ctx, apartmentID, owner.Side); err != nil {
			return fmt.Errorf("insert side: %w", err)
		}
		if err := uc.store.InsertOwner(ctx, owner); err != nil {
			return err
		}
		return nil
	})
}
