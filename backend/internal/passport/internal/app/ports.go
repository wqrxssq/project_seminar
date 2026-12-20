// Package app holds passport use cases and the ports they need.
package app

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/passport/internal/domain"
)

// Store persists apartments. Owner is not stored here.
type Store interface {
	Insert(ctx context.Context, apt domain.Apartment) error
	Get(ctx context.Context, id domain.ApartmentID) (domain.Apartment, error)
	Activate(ctx context.Context, id domain.ApartmentID) error
	DeleteProvisioning(ctx context.Context, id domain.ApartmentID) error
	ListActiveByIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Apartment, error)
}

// Membership is the access service passport must ask before returning data.
type Membership interface {
	ClaimOwner(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID, role domain.Role, limit int) error
	Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error)
	ListUserApartments(ctx context.Context, userID domain.UserID) ([]UserApartment, error)
	ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error)
}

// UserApartment is one membership row used to assemble the caller's list.
type UserApartment struct {
	ApartmentID domain.ApartmentID
	Role        domain.Role
}

// Entitlements answers the apartment cap. R3.1 uses an always-allow stub.
type Entitlements interface {
	ApartmentLimit(ctx context.Context, userID domain.UserID) (int, error)
}

// IDGenerator issues apartment ids. The adapter uses UUID.
type IDGenerator interface {
	NewApartmentID() domain.ApartmentID
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when the apartment row is missing.
var ErrNotFound = errors.New("not found")
