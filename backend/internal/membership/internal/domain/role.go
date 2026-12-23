package domain

import (
	"errors"
	"fmt"
)

// Role is the caller's place in an apartment.
type Role string

const (
	RoleLandlord Role = "landlord"
	RoleTenant   Role = "tenant"
	RoleResident Role = "resident"
)

// Side is one occupancy of an apartment. A resident sits on the landlord side
// until a tenant invite turns that person into a landlord (R3.2).
type Side string

const (
	SideLandlord Side = "landlord"
	SideTenant   Side = "tenant"
)

// ErrInvalidRole is returned when the role is not one of the three product roles.
var ErrInvalidRole = errors.New("invalid role")

// ParseRole accepts landlord, tenant, or resident.
func ParseRole(raw string) (Role, error) {
	switch Role(raw) {
	case RoleLandlord, RoleTenant, RoleResident:
		return Role(raw), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidRole, raw)
	}
}

// SideForRole maps a creating role onto the side that ClaimOwner opens.
func SideForRole(role Role) (Side, error) {
	switch role {
	case RoleLandlord, RoleResident:
		return SideLandlord, nil
	case RoleTenant:
		return SideTenant, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidRole, role)
	}
}
