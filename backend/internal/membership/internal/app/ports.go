// Package app holds membership use cases and the ports they need.
package app

import (
	"context"
	"errors"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// Store persists sides, memberships, and invites. Writes run inside TxManager.
type Store interface {
	LockUser(ctx context.Context, userID domain.UserID) error
	LockApartment(ctx context.Context, apartmentID domain.ApartmentID) error
	GetMembership(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Membership, error)
	CountByUser(ctx context.Context, userID domain.UserID) (int, error)
	CountBySide(ctx context.Context, apartmentID domain.ApartmentID, side domain.Side) (int, error)
	InsertSide(ctx context.Context, apartmentID domain.ApartmentID, side domain.Side) error
	InsertOwner(ctx context.Context, m domain.Membership) error
	InsertMember(ctx context.Context, m domain.Membership) error
	UpdateRole(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role) error
	ClearOwner(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error
	SetOwner(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error
	DeleteMembership(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) error
	ListByUser(ctx context.Context, userID domain.UserID) ([]domain.Membership, error)
	ListByApartment(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Membership, error)
	GetTenantGeneration(ctx context.Context, apartmentID domain.ApartmentID) (int, error)
	BumpTenantGeneration(ctx context.Context, apartmentID domain.ApartmentID) error
	DeleteSideMemberships(ctx context.Context, apartmentID domain.ApartmentID, side domain.Side) error
	DeleteInvitesBySide(ctx context.Context, apartmentID domain.ApartmentID, side domain.Side) error
	InsertInvite(ctx context.Context, invite domain.Invite) error
	GetInvite(ctx context.Context, code string) (domain.Invite, error)
	GetInviteForUpdate(ctx context.Context, code string) (domain.Invite, error)
	ExpireInvite(ctx context.Context, code string, expiresAt time.Time) error
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// Premium reports whether a user currently has Premium.
// Billing owns entitlement; membership asks over gRPC.
// Same-side invites also ask the apartment landlord/resident payer (FR-19).
type Premium interface {
	HasPremium(ctx context.Context, userID domain.UserID) (bool, error)
}

// Clock supplies the current time so invite expiry can be tested.
type Clock interface {
	Now() time.Time
}

// InviteCodes issues unguessable invite codes.
type InviteCodes interface {
	NewCode() (string, error)
}

// ErrNotFound is returned by Store when a membership or invite row is missing.
var ErrNotFound = errors.New("not found")
