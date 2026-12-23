// Package app holds membership use cases and the ports they need.
package app

import (
	"context"
	"errors"

	"github.com/wqrxssq/project_seminar/backend/internal/membership/internal/domain"
)

// Store persists sides and memberships. ClaimOwner runs inside TxManager.
type Store interface {
	LockUser(ctx context.Context, userID domain.UserID) error
	GetMembership(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Membership, error)
	CountByUser(ctx context.Context, userID domain.UserID) (int, error)
	InsertSide(ctx context.Context, apartmentID domain.ApartmentID, side domain.Side) error
	InsertOwner(ctx context.Context, m domain.Membership) error
	ListByUser(ctx context.Context, userID domain.UserID) ([]domain.Membership, error)
	ListByApartment(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Membership, error)
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when a membership row is missing.
var ErrNotFound = errors.New("not found")
