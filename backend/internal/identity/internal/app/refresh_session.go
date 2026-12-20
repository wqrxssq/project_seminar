package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// RefreshSession rotates a refresh token and issues a new access JWT.
type RefreshSession struct {
	store   LoginStore
	tx      TxManager
	refresh RefreshGenerator
	tokens  TokenIssuer
	clock   Clock
}

func NewRefreshSession(store LoginStore, tx TxManager, refresh RefreshGenerator, tokens TokenIssuer, clock Clock) *RefreshSession {
	return &RefreshSession{store: store, tx: tx, refresh: refresh, tokens: tokens, clock: clock}
}

// Handle rejects unknown, expired, revoked, and reused refresh tokens.
func (uc *RefreshSession) Handle(ctx context.Context, rawRefresh string) (SessionTokens, error) {
	if rawRefresh == "" {
		return SessionTokens{}, domain.ErrRefreshRejected
	}
	var out SessionTokens
	var rejected error
	err := uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		tokens, err := uc.rotate(ctx, rawRefresh)
		if errors.Is(err, domain.ErrRefreshRejected) {
			// Reuse detection revokes the session; that write must commit.
			rejected = err
			return nil
		}
		if err != nil {
			return err
		}
		out = tokens
		return nil
	})
	if err != nil {
		return SessionTokens{}, err
	}
	if rejected != nil {
		return SessionTokens{}, rejected
	}
	return out, nil
}

func (uc *RefreshSession) rotate(ctx context.Context, rawRefresh string) (SessionTokens, error) {
	now := uc.clock.Now().UTC()
	hash := uc.refresh.HashRefresh(rawRefresh)

	if reused, err := uc.store.GetSessionByPrevRefreshHash(ctx, hash); err == nil {
		_ = uc.store.RevokeSession(ctx, reused.ID, reused.UserID, now)
		return SessionTokens{}, domain.ErrRefreshRejected
	} else if !errors.Is(err, ErrNotFound) {
		return SessionTokens{}, fmt.Errorf("lookup reused refresh: %w", err)
	}

	session, err := uc.store.GetSessionByRefreshHashForUpdate(ctx, hash)
	if errors.Is(err, ErrNotFound) {
		return SessionTokens{}, domain.ErrRefreshRejected
	}
	if err != nil {
		return SessionTokens{}, fmt.Errorf("lookup refresh: %w", err)
	}
	if session.Revoked || !now.Before(session.ExpiresAt) {
		return SessionTokens{}, domain.ErrRefreshRejected
	}

	plain, newHash, err := uc.refresh.RefreshToken()
	if err != nil {
		return SessionTokens{}, fmt.Errorf("draw refresh token: %w", err)
	}
	if err := uc.store.RotateSessionRefresh(ctx, session.ID, newHash, hash, now.Add(domain.RefreshTTL)); err != nil {
		if errors.Is(err, ErrNotFound) {
			return SessionTokens{}, domain.ErrRefreshRejected
		}
		return SessionTokens{}, fmt.Errorf("rotate refresh: %w", err)
	}
	access, expiresIn, err := uc.tokens.IssueSession(session.UserID, session.ID)
	if err != nil {
		return SessionTokens{}, fmt.Errorf("issue access token: %w", err)
	}
	return SessionTokens{AccessToken: access, RefreshToken: plain, ExpiresIn: expiresIn}, nil
}
