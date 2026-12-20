package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// AcceptInvite joins the signed-in caller to the invited role.
type AcceptInvite struct {
	store   Store
	tx      TxManager
	premium Premium
	clock   Clock
}

func NewAcceptInvite(store Store, tx TxManager, premium Premium, clock Clock) *AcceptInvite {
	return &AcceptInvite{store: store, tx: tx, premium: premium, clock: clock}
}

func (uc *AcceptInvite) Handle(ctx context.Context, rawCode, rawUserID string) (domain.Membership, error) {
	code, err := domain.ParseInviteCode(rawCode)
	if err != nil {
		return domain.Membership{}, err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Membership{}, err
	}

	var accepted domain.Membership
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		invite, err := uc.store.GetInviteForUpdate(ctx, code)
		if errors.Is(err, ErrNotFound) {
			return domain.ErrInviteNotFound
		}
		if err != nil {
			return fmt.Errorf("load invite: %w", err)
		}
		if invite.Expired(uc.clock.Now()) {
			return domain.ErrInviteExpired
		}
		if err := uc.store.LockApartment(ctx, invite.ApartmentID); err != nil {
			return fmt.Errorf("lock apartment: %w", err)
		}

		existing, err := uc.store.GetMembership(ctx, invite.ApartmentID, userID)
		if err == nil {
			if existing.Side == invite.InvitedSide {
				accepted = existing
				return nil
			}
			return domain.ErrAlreadyMember
		}
		if !errors.Is(err, ErrNotFound) {
			return fmt.Errorf("load membership: %w", err)
		}

		held, err := uc.store.CountBySide(ctx, invite.ApartmentID, invite.InvitedSide)
		if err != nil {
			return fmt.Errorf("count side: %w", err)
		}
		if held == 0 {
			owner, err := domain.NewOwner(invite.ApartmentID, userID, invite.InvitedRole)
			if err != nil {
				return err
			}
			if err := uc.store.InsertSide(ctx, invite.ApartmentID, invite.InvitedSide); err != nil {
				return fmt.Errorf("insert side: %w", err)
			}
			if err := uc.store.InsertOwner(ctx, owner); err != nil {
				return err
			}
			if err := uc.convertLiveInInviter(ctx, invite); err != nil {
				return err
			}
			accepted = owner
			return nil
		}

		ok, err := uc.premium.HasPremium(ctx, invite.CreatedBy)
		if err != nil {
			return fmt.Errorf("premium: %w", err)
		}
		if !ok {
			return domain.ErrPremiumRequired
		}
		member, err := domain.NewMember(invite.ApartmentID, userID, invite.InvitedRole)
		if err != nil {
			return err
		}
		if err := uc.store.InsertMember(ctx, member); err != nil {
			return err
		}
		accepted = member
		return nil
	})
	return accepted, err
}

func (uc *AcceptInvite) convertLiveInInviter(ctx context.Context, invite domain.Invite) error {
	if invite.InvitedRole != domain.RoleTenant {
		return nil
	}
	inviter, err := uc.store.GetMembership(ctx, invite.ApartmentID, invite.CreatedBy)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load inviter: %w", err)
	}
	next, err := inviter.BecomeLandlord()
	if err != nil {
		return err
	}
	if next.Role == inviter.Role {
		return nil
	}
	if err := uc.store.UpdateRole(ctx, invite.ApartmentID, invite.CreatedBy, next.Role); err != nil {
		return fmt.Errorf("convert resident: %w", err)
	}
	return nil
}
