package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// RemoveMember closes one co-member on the owner side.
type RemoveMember struct {
	store Store
	tx    TxManager
}

func NewRemoveMember(store Store, tx TxManager) *RemoveMember {
	return &RemoveMember{store: store, tx: tx}
}

func (uc *RemoveMember) Handle(ctx context.Context, rawApartmentID, rawUserID, rawMemberID string) error {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return err
	}
	memberID, err := domain.ParseUserID(rawMemberID)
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
		if memberID == userID {
			return domain.ErrWrongSide
		}
		target, err := uc.store.GetMembership(ctx, apartmentID, memberID)
		if errors.Is(err, ErrNotFound) {
			return domain.ErrWrongSide
		}
		if err != nil {
			return fmt.Errorf("load member: %w", err)
		}
		if target.Side != caller.Side || target.Owner {
			return domain.ErrWrongSide
		}
		if err := uc.store.DeleteMembership(ctx, apartmentID, memberID); err != nil {
			return fmt.Errorf("delete membership: %w", err)
		}
		return nil
	})
}
