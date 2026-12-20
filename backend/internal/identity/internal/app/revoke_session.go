package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// RevokeSession ends the session named by the access token sid.
type RevokeSession struct {
	store LoginStore
	clock Clock
}

func NewRevokeSession(store LoginStore, clock Clock) *RevokeSession {
	return &RevokeSession{store: store, clock: clock}
}

// Handle revokes only the current session. A missing sid is unauthorized:
// stub tokens without a session cannot log out a product session.
func (uc *RevokeSession) Handle(ctx context.Context, rawUserID, rawSessionID string) error {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return domain.ErrSessionNotFound
	}
	sessionID, err := domain.ParseSessionID(rawSessionID)
	if err != nil {
		return domain.ErrSessionNotFound
	}
	err = uc.store.RevokeSession(ctx, sessionID, userID, uc.clock.Now().UTC())
	if errors.Is(err, ErrNotFound) {
		// Already revoked or unknown: logout stays idempotent for a valid caller
		// only when the session belongs to them. Unknown sid is still success
		// so a retry after 204 does not fail.
		session, getErr := uc.store.GetSessionByID(ctx, sessionID)
		if errors.Is(getErr, ErrNotFound) {
			return nil
		}
		if getErr != nil {
			return fmt.Errorf("load session: %w", getErr)
		}
		if session.UserID != userID {
			return domain.ErrSessionNotFound
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}
