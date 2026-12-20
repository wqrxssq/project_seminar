package domain

import (
	"errors"
	"fmt"
)

var (
	// ErrNotMember is returned when the user has no role in the apartment.
	ErrNotMember = errors.New("not a member")
	// ErrAlreadyMember is returned when the user already occupies a side.
	ErrAlreadyMember = errors.New("already a member")
	// ErrSideHasOwner is returned when ClaimOwner finds a different owner.
	ErrSideHasOwner = errors.New("side already has an owner")
	// ErrApartmentLimit is returned when the caller already holds the allowed slots.
	ErrApartmentLimit = errors.New("apartment limit reached")
	// ErrInvalidLimit is returned when the apartment limit is not positive.
	ErrInvalidLimit = errors.New("invalid apartment limit")
	// ErrNotOwner is returned when the caller is a member but not the side owner.
	ErrNotOwner = errors.New("not the owner")
	// ErrWrongSide is returned when the target is not a co-member of the caller's side.
	ErrWrongSide = errors.New("wrong side")
	// ErrPremiumRequired is returned when a second person would join a side without Premium.
	ErrPremiumRequired = errors.New("premium required")
	// ErrInviteNotFound is returned when the invite code is unknown.
	ErrInviteNotFound = errors.New("invite not found")
	// ErrInviteExpired is returned when the invite is older than 7x24 hours.
	ErrInviteExpired = errors.New("invite expired")
	// ErrInvalidInviteKind is returned when kind is not counterparty or same_side.
	ErrInvalidInviteKind = errors.New("invalid invite kind")
	// ErrInvalidInviteCode is returned when the invite code is empty.
	ErrInvalidInviteCode = errors.New("invalid invite code")
)

// Membership is one person's place in one apartment.
type Membership struct {
	ApartmentID ApartmentID
	UserID      UserID
	Role        Role
	Side        Side
	Owner       bool
}

// NewOwner builds the creating membership. The creator is the only owner of the side.
func NewOwner(apartmentID ApartmentID, userID UserID, role Role) (Membership, error) {
	side, err := SideForRole(role)
	if err != nil {
		return Membership{}, err
	}
	if apartmentID == "" {
		return Membership{}, ErrInvalidApartmentID
	}
	if userID == "" {
		return Membership{}, ErrInvalidUserID
	}
	return Membership{
		ApartmentID: apartmentID,
		UserID:      userID,
		Role:        role,
		Side:        side,
		Owner:       true,
	}, nil
}

// SameClaim reports whether existing is already the owner ClaimOwner would write.
func (m Membership) SameClaim(role Role) bool {
	return m.Owner && m.Role == role
}

// NewMember builds a non-owner membership on the side that matches role.
func NewMember(apartmentID ApartmentID, userID UserID, role Role) (Membership, error) {
	owner, err := NewOwner(apartmentID, userID, role)
	if err != nil {
		return Membership{}, err
	}
	owner.Owner = false
	return owner, nil
}

// BecomeLandlord turns a live-in resident into the landlord of the same side.
func (m Membership) BecomeLandlord() (Membership, error) {
	if m.Role != RoleResident {
		return m, nil
	}
	m.Role = RoleLandlord
	return m, nil
}

// DefaultTenantGeneration is the occupancy number of a tenant side that has
// never been closed. A missing tenant side uses the same value.
const DefaultTenantGeneration = 1

// CloseTenantSideError reports why this membership cannot close the tenant side.
// Only the landlord-side owner may do so (FR-7).
func (m Membership) CloseTenantSideError() error {
	if m.Side != SideLandlord {
		return ErrWrongSide
	}
	if !m.Owner {
		return ErrNotOwner
	}
	return nil
}

// CheckLimit refuses a new apartment when the user already holds limit slots.
func CheckLimit(held, limit int) error {
	if limit < 1 {
		return fmt.Errorf("%w: %d", ErrInvalidLimit, limit)
	}
	if held >= limit {
		return ErrApartmentLimit
	}
	return nil
}
