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
	ListActiveIDs(ctx context.Context) ([]domain.ApartmentID, error)
	InsertRoom(ctx context.Context, room domain.Room) error
	GetRoom(ctx context.Context, apartmentID domain.ApartmentID, roomID domain.RoomID) (domain.Room, error)
	UpdateRoom(ctx context.Context, room domain.Room) error
	ListRooms(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Room, error)
	ListRoomsByApartmentIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Room, error)
	InsertAppliance(ctx context.Context, appliance domain.Appliance) error
	GetAppliance(ctx context.Context, apartmentID domain.ApartmentID, applianceID domain.ApplianceID) (domain.Appliance, error)
	UpdateAppliance(ctx context.Context, appliance domain.Appliance) error
	ListAppliances(ctx context.Context, apartmentID domain.ApartmentID) ([]domain.Appliance, error)
	ListAppliancesByApartmentIDs(ctx context.Context, ids []domain.ApartmentID) ([]domain.Appliance, error)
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

// Entitlements answers the apartment cap of 1 or 5.
type Entitlements interface {
	ApartmentLimit(ctx context.Context, userID domain.UserID) (int, error)
}

// IDGenerator issues apartment, room, and appliance ids. The adapter uses UUID.
type IDGenerator interface {
	NewApartmentID() domain.ApartmentID
	NewRoomID() domain.RoomID
	NewApplianceID() domain.ApplianceID
}

// Events writes appliance.replaced on the current transaction.
type Events interface {
	ApplianceReplaced(ctx context.Context, appliance domain.Appliance) error
}

// TxManager runs fn in one database transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(context.Context) error) error
}

const (
	// EventApplianceReplaced is consumed by history (R7).
	EventApplianceReplaced = "appliance.replaced"
)

// ErrNotFound is returned by Store when the apartment row is missing.
var ErrNotFound = errors.New("not found")
