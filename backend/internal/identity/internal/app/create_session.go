package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// SessionTokens is the pair returned after a successful login or refresh.
type SessionTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// CreateSession exchanges a phone and OTP for a session.
type CreateSession struct {
	store   LoginStore
	tx      TxManager
	hasher  CodeHasher
	refresh RefreshGenerator
	tokens  TokenIssuer
	clock   Clock
}

func NewCreateSession(store LoginStore, tx TxManager, hasher CodeHasher, refresh RefreshGenerator, tokens TokenIssuer, clock Clock) *CreateSession {
	return &CreateSession{store: store, tx: tx, hasher: hasher, refresh: refresh, tokens: tokens, clock: clock}
}

// Handle creates the user on first successful login. Wrong, expired, reused,
// or locked codes return domain.ErrSignInRejected.
func (uc *CreateSession) Handle(ctx context.Context, rawPhone, rawCode string) (SessionTokens, error) {
	phone, err := domain.ParsePhone(rawPhone)
	if err != nil {
		return SessionTokens{}, err
	}
	code, err := domain.ParseSignInCode(rawCode)
	if err != nil {
		return SessionTokens{}, domain.ErrSignInRejected
	}

	var out SessionTokens
	var rejected error
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		tokens, err := uc.exchange(ctx, phone, code)
		if errors.Is(err, domain.ErrSignInRejected) {
			// Attempt counters and lockouts must survive the rejection.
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

func (uc *CreateSession) exchange(ctx context.Context, phone domain.Phone, code string) (SessionTokens, error) {
	now := uc.clock.Now().UTC()
	rec, err := uc.store.GetSignInCodeForUpdate(ctx, phone)
	if errors.Is(err, ErrNotFound) {
		return SessionTokens{}, domain.ErrSignInRejected
	}
	if err != nil {
		return SessionTokens{}, fmt.Errorf("load sign-in code: %w", err)
	}
	if rec.Consumed || !now.Before(rec.ExpiresAt) || rec.Attempts >= domain.SignInMaxAttempts {
		return SessionTokens{}, domain.ErrSignInRejected
	}
	if !uc.hasher.Equal(phone, code, rec.CodeHash) {
		attempts, incErr := uc.store.IncrementSignInAttempts(ctx, phone)
		if errors.Is(incErr, ErrNotFound) {
			return SessionTokens{}, domain.ErrSignInRejected
		}
		if incErr != nil {
			return SessionTokens{}, fmt.Errorf("count sign-in attempt: %w", incErr)
		}
		if attempts >= domain.SignInMaxAttempts {
			if consumeErr := uc.store.ConsumeSignInCode(ctx, phone, now); consumeErr != nil && !errors.Is(consumeErr, ErrNotFound) {
				return SessionTokens{}, fmt.Errorf("lock sign-in code: %w", consumeErr)
			}
		}
		return SessionTokens{}, domain.ErrSignInRejected
	}
	if err := uc.store.ConsumeSignInCode(ctx, phone, now); err != nil {
		if errors.Is(err, ErrNotFound) {
			return SessionTokens{}, domain.ErrSignInRejected
		}
		return SessionTokens{}, fmt.Errorf("consume sign-in code: %w", err)
	}

	user, err := uc.store.GetUserByPhone(ctx, phone)
	if errors.Is(err, ErrNotFound) {
		user, err = uc.store.InsertUser(ctx, phone)
	}
	if err != nil {
		return SessionTokens{}, fmt.Errorf("load user: %w", err)
	}

	plain, hash, err := uc.refresh.RefreshToken()
	if err != nil {
		return SessionTokens{}, fmt.Errorf("draw refresh token: %w", err)
	}
	session, err := uc.store.InsertSession(ctx, user.ID, hash, now.Add(domain.RefreshTTL))
	if err != nil {
		return SessionTokens{}, fmt.Errorf("insert session: %w", err)
	}
	access, expiresIn, err := uc.tokens.IssueSession(user.ID, session.ID)
	if err != nil {
		return SessionTokens{}, fmt.Errorf("issue access token: %w", err)
	}
	return SessionTokens{AccessToken: access, RefreshToken: plain, ExpiresIn: expiresIn}, nil
}
