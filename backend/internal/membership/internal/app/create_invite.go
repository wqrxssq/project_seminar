package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// CreateInvite issues a 7×24h link for the caller apartment.
type CreateInvite struct {
	store   Store
	tx      TxManager
	premium Premium
	clock   Clock
	codes   InviteCodes
}

func NewCreateInvite(store Store, tx TxManager, premium Premium, clock Clock, codes InviteCodes) *CreateInvite {
	return &CreateInvite{store: store, tx: tx, premium: premium, clock: clock, codes: codes}
}

func (uc *CreateInvite) Handle(ctx context.Context, rawApartmentID, rawUserID, rawKind string) (domain.Invite, error) {
	apartmentID, err := domain.ParseApartmentID(rawApartmentID)
	if err != nil {
		return domain.Invite{}, err
	}
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.Invite{}, err
	}
	kind, err := domain.ParseInviteKind(rawKind)
	if err != nil {
		return domain.Invite{}, err
	}

	var created domain.Invite
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		member, err := uc.store.GetMembership(ctx, apartmentID, userID)
		if errors.Is(err, ErrNotFound) {
			return domain.ErrNotMember
		}
		if err != nil {
			return fmt.Errorf("load membership: %w", err)
		}
		if kind == domain.InviteSameSide {
			if err := requireSameSidePremium(ctx, uc.store, uc.premium, apartmentID, userID); err != nil {
				return err
			}
		}
		code, err := uc.codes.NewCode()
		if err != nil {
			return fmt.Errorf("invite code: %w", err)
		}
		invite, err := domain.NewInvite(code, apartmentID, userID, kind, member.Role, uc.clock.Now())
		if err != nil {
			return err
		}
		if err := uc.store.InsertInvite(ctx, invite); err != nil {
			return fmt.Errorf("insert invite: %w", err)
		}
		created = invite
		return nil
	})
	return created, err
}
