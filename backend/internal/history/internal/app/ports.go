package app

import (
	"context"
	"errors"
	"time"

	"github.com/wqrxssq/project_seminar/backend/internal/history/internal/domain"
)

// Store persists the append-only feed.
type Store interface {
	Insert(ctx context.Context, entry domain.Entry) error
	List(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Entry, error)
}

// Membership authorizes apartment access and lists who is present now.
type Membership interface {
	Authorize(ctx context.Context, apartmentID domain.ApartmentID, userID domain.UserID) (domain.Role, error)
	ListMembers(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Member, error)
}

// Premium asks billing whether a user has Premium.
type Premium interface {
	HasPremium(ctx context.Context, userID domain.UserID) (bool, error)
}

// Clock supplies the feed timestamp.
type Clock interface {
	Now() time.Time
}

// IDGenerator issues entry ids.
type IDGenerator interface {
	NewEntryID() domain.EntryID
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

// ErrNotFound is returned by Store when a row is missing.
var ErrNotFound = errors.New("not found")

const (
	EventApplianceReplaced    = "appliance.replaced"
	EventMaintenanceCompleted = "maintenance.completed"
	EventPaymentSettled       = "payment.settled"
)
