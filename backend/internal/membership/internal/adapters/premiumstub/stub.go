// Package premiumstub is the R3.2 stand-in for billing Premium checks.
// Real entitlement belongs to R4; this adapter does not talk to a store.
package premiumstub

import (
	"context"
	"sync"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

const (
	// ModeDeny treats every caller as the base plan.
	ModeDeny = "deny"
	// ModeAllow treats every caller as Premium.
	ModeAllow = "allow"
	// ModeUsers grants Premium only after Grant, used by local debug HTTP.
	ModeUsers = "users"
)

var _ app.Premium = (*Stub)(nil)

// Stub answers HasPremium from MEMBERSHIP_PREMIUM_STUB, not from a receipt.
type Stub struct {
	mode  string
	mu    sync.Mutex
	users map[domain.UserID]struct{}
}

func New(mode string) *Stub {
	switch mode {
	case ModeAllow, ModeUsers:
	default:
		mode = ModeDeny
	}
	return &Stub{mode: mode, users: make(map[domain.UserID]struct{})}
}

func (s *Stub) HasPremium(_ context.Context, userID domain.UserID) (bool, error) {
	switch s.mode {
	case ModeAllow:
		return true, nil
	case ModeUsers:
		s.mu.Lock()
		defer s.mu.Unlock()
		_, ok := s.users[userID]
		return ok, nil
	default:
		return false, nil
	}
}

// Grant marks userID as Premium in ModeUsers. Other modes ignore it.
func (s *Stub) Grant(userID domain.UserID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[userID] = struct{}{}
}
