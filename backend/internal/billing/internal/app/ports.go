// Package app holds billing use cases and the ports they need.
package app

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// Store persists entitlements and unique store receipts.
type Store interface {
	GetPlan(ctx context.Context, userID domain.UserID) (domain.Plan, error)
	GrantPremium(ctx context.Context, userID domain.UserID, store domain.Store, receipt string) error
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// StoreVerifier asks App Store, Google Play, or the local fake whether a receipt paid.
type StoreVerifier interface {
	Verify(ctx context.Context, store domain.Store, receipt string) (bool, error)
}

// Membership answers occupancy so billing can enforce NFR-8 without reading
// membership tables.
type Membership interface {
	ListUserApartments(ctx context.Context, userID domain.UserID) ([]domain.Occupancy, error)
	ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error)
}

// ErrNotFound is returned by Store when the entitlement row is missing.
var ErrNotFound = errors.New("not found")
