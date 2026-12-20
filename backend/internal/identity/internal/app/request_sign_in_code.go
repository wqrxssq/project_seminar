package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// RequestSignInCode stores a hashed OTP and asks SMS to deliver it.
type RequestSignInCode struct {
	store  LoginStore
	sms    SMSSender
	hasher CodeHasher
	codes  CodeGenerator
	clock  Clock
}

func NewRequestSignInCode(store LoginStore, sms SMSSender, hasher CodeHasher, codes CodeGenerator, clock Clock) *RequestSignInCode {
	return &RequestSignInCode{store: store, sms: sms, hasher: hasher, codes: codes, clock: clock}
}

// Handle accepts a valid phone. Cooldown and the send cap succeed without a
// new SMS so the public 202 does not leak whether a code was dispatched.
func (uc *RequestSignInCode) Handle(ctx context.Context, rawPhone string) error {
	phone, err := domain.ParsePhone(rawPhone)
	if err != nil {
		return err
	}

	now := uc.clock.Now().UTC()
	rec, err := uc.store.GetSignInCode(ctx, phone)
	switch {
	case err == nil:
		if now.Sub(rec.SentAt) < domain.SignInResendCooldown {
			return nil
		}
		if now.Sub(rec.WindowStartedAt) < domain.SignInSendWindow && rec.SendCount >= domain.SignInMaxSends {
			return nil
		}
	case errors.Is(err, ErrNotFound):
		rec = SignInRecord{Phone: phone, WindowStartedAt: now}
	default:
		return fmt.Errorf("load sign-in code: %w", err)
	}

	code, err := uc.codes.SignInCode()
	if err != nil {
		return fmt.Errorf("generate sign-in code: %w", err)
	}

	sendCount := 1
	windowStart := now
	if rec.SendCount > 0 && now.Sub(rec.WindowStartedAt) < domain.SignInSendWindow {
		sendCount = rec.SendCount + 1
		windowStart = rec.WindowStartedAt
	}

	if err := uc.store.SaveSignInCode(ctx, SignInRecord{
		Phone:           phone,
		CodeHash:        uc.hasher.Hash(phone, code),
		ExpiresAt:       now.Add(domain.SignInCodeTTL),
		SentAt:          now,
		SendCount:       sendCount,
		WindowStartedAt: windowStart,
	}); err != nil {
		return fmt.Errorf("save sign-in code: %w", err)
	}
	if err := uc.sms.Send(ctx, phone, code); err != nil {
		return fmt.Errorf("send sign-in code: %w", err)
	}
	return nil
}
