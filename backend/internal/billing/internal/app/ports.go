// Package app holds billing use cases and the ports they need.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

// Store persists entitlements, unique store receipts, and processed notifications.
type Store interface {
	GetRecord(ctx context.Context, userID domain.UserID) (domain.Record, error)
	GrantPremium(ctx context.Context, userID domain.UserID, store domain.Store, receipt string, expiresAt time.Time) error
	SetPremiumUntil(ctx context.Context, userID domain.UserID, expiresAt time.Time) error
	RevokePremium(ctx context.Context, userID domain.UserID) error
	UserByReceipt(ctx context.Context, store domain.Store, receipt string) (domain.UserID, error)
	RememberNotification(ctx context.Context, store domain.Store, notificationID string) error
	ExpirePremium(ctx context.Context, userID domain.UserID, expiresAt time.Time) error
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// StoreVerifier asks App Store, Google Play, or the local fake whether a receipt paid.
type StoreVerifier interface {
	Verify(ctx context.Context, store domain.Store, receipt string) (bool, error)
}

// NotifyAuth carries the fake shared secret and the live Authorization header.
type NotifyAuth struct {
	Secret        string
	Authorization string
}

// NotificationParser authenticates and decodes App Store or Google Play events.
type NotificationParser interface {
	Parse(ctx context.Context, store domain.Store, payload []byte, auth NotifyAuth) (domain.Notification, error)
}

// Clock supplies wall time so expiry can be tested without sleeping.
type Clock interface {
	Now() time.Time
}

// Membership answers occupancy so billing can enforce NFR-8 without reading
// membership tables.
type Membership interface {
	ListUserApartments(ctx context.Context, userID domain.UserID) ([]domain.Occupancy, error)
	ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error)
}

// ErrNotFound is returned by Store when the entitlement or receipt row is missing.
var ErrNotFound = errors.New("not found")

// ErrNotificationSeen is returned when the same store notification was already applied.
var ErrNotificationSeen = errors.New("notification already processed")
