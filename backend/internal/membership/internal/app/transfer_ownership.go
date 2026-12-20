package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// TransferOwnership moves the single owner flag to another member of the same side.
type TransferOwnership struct {
	store Store
	tx    TxManager
}

func NewTransferOwnership(store Store, tx TxManager) *TransferOwnership {
	return &TransferOwnership{store: store, tx: tx}
}

func (uc *TransferOwnership) Handle(ctx context.Context, rawApartmentID, rawUserID, rawNewOwnerID string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return err
	}
	newOwnerID, err := domain.ParseUserID(rawNewOwnerID)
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
		if !caller.Owner {
			return domain.ErrNotOwner
		}
		if newOwnerID == userID {
			return domain.ErrAlreadyMember
		}
		target, err := uc.store.GetMembership(ctx, apartmentID, newOwnerID)
		if errors.Is(err, ErrNotFound) {
			return domain.ErrWrongSide
		}
		if err != nil {
			return fmt.Errorf("load target: %w", err)
		}
		if target.Side != caller.Side {
			return domain.ErrWrongSide
		}
		if err := uc.store.ClearOwner(ctx, apartmentID, userID); err != nil {
			return fmt.Errorf("clear owner: %w", err)
		}
		if err := uc.store.SetOwner(ctx, apartmentID, newOwnerID); err != nil {
			return fmt.Errorf("set owner: %w", err)
		}
		return nil
	})
}
