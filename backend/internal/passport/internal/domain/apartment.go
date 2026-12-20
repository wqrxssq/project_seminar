package domain

import "fmt"

// Status is the apartment lifecycle. Create writes provisioning, then active.
type Status string

const (
	StatusProvisioning Status = "provisioning"
	StatusActive       Status = "active"
)

// Apartment is the passport aggregate root. Owner is not stored here.
type Apartment struct {
	ID     ApartmentID
	Status Status
}

// NewApartment starts a provisioning apartment. The id is issued by the caller.
func NewApartment(id ApartmentID) (Apartment, error) {
	if id == "" {
		return Apartment{}, ErrInvalidApartmentID
	}
	return Apartment{ID: id, Status: StatusProvisioning}, nil
}

// Activate moves a provisioning apartment to active after ClaimOwner succeeds.
func (a Apartment) Activate() (Apartment, error) {
	if a.Status != StatusProvisioning {
		return Apartment{}, fmt.Errorf("%w: status %s", ErrApartmentNotFound, a.Status)
	}
	a.Status = StatusActive
	return a, nil
}

// ParseStatus accepts the two lifecycle values stored in Postgres.
func ParseStatus(raw string) (Status, error) {
	switch Status(raw) {
	case StatusProvisioning, StatusActive:
		return Status(raw), nil
	default:
		return "", fmt.Errorf("%w: status %q", ErrApartmentNotFound, raw)
	}
}

// Member is assembled from membership. Passport does not persist it.
type Member struct {
	UserID UserID
	Role   Role
	Owner  bool
}

// View is the passport returned to the caller.
type View struct {
	Apartment  Apartment
	Role       Role
	Members    []Member
	Rooms      []Room
	Appliances []Appliance
}
