package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// PreviewInvite reports the apartment and invited role for a live code.
// It does not write membership.
type PreviewInvite struct {
	store Store
	clock Clock
}

func NewPreviewInvite(store Store, clock Clock) *PreviewInvite {
	return &PreviewInvite{store: store, clock: clock}
}

func (uc *PreviewInvite) Handle(ctx context.Context, rawCode, rawUserID string) (domain.Invite, error) {
	code, err := domain.ParseInviteCode(rawCode)
	if err != nil {
		return domain.Invite{}, err
	}
	if _, err := domain.ParseUserID(rawUserID); err != nil {
		return domain.Invite{}, err
	}

	invite, err := uc.store.GetInvite(ctx, code)
	if errors.Is(err, ErrNotFound) {
		return domain.Invite{}, domain.ErrInviteNotFound
	}
	if err != nil {
		return domain.Invite{}, fmt.Errorf("load invite: %w", err)
	}
	if invite.Expired(uc.clock.Now()) {
		return domain.Invite{}, domain.ErrInviteExpired
	}
	return invite, nil
}
