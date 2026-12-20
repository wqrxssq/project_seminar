package domain

import (
	"fmt"
	"time"
)

// InviteTTL is the lifetime of an invite from creation (c4: 7×24 hours).
const InviteTTL = 7 * 24 * time.Hour

// InviteKind is counterparty (the other role) or same_side (Premium).
type InviteKind string

const (
	InviteCounterparty InviteKind = "counterparty"
	InviteSameSide     InviteKind = "same_side"
)

// ParseInviteKind accepts counterparty or same_side.
func ParseInviteKind(raw string) (InviteKind, error) {
	switch InviteKind(raw) {
	case InviteCounterparty, InviteSameSide:
		return InviteKind(raw), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidInviteKind, raw)
	}
}

// ParseInviteCode accepts a non-empty invite code. The code must not encode
// an apartment id; lookup is by the opaque value only.
func ParseInviteCode(raw string) (string, error) {
	if raw == "" {
		return "", ErrInvalidInviteCode
	}
	return raw, nil
}

// OppositeRole is the role a counterparty invite offers.
func OppositeRole(role Role) (Role, error) {
	switch role {
	case RoleLandlord, RoleResident:
		return RoleTenant, nil
	case RoleTenant:
		return RoleLandlord, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidRole, role)
	}
}

// InvitedRole is the role written on the invite for this caller and kind.
func InvitedRole(kind InviteKind, inviter Role) (Role, error) {
	if kind == InviteSameSide {
		if _, err := SideForRole(inviter); err != nil {
			return "", err
		}
		return inviter, nil
	}
	if kind != InviteCounterparty {
		return "", fmt.Errorf("%w: %q", ErrInvalidInviteKind, kind)
	}
	return OppositeRole(inviter)
}

// Invite is a 7×24h link into one apartment role.
type Invite struct {
	Code        string
	ApartmentID ApartmentID
	Kind        InviteKind
	InvitedRole Role
	InvitedSide Side
	CreatedBy   UserID
	CreatedAt   time.Time
	ExpiresAt   time.Time
}

// NewInvite builds an invite that expires InviteTTL after createdAt.
func NewInvite(code string, apartmentID ApartmentID, createdBy UserID, kind InviteKind, inviter Role, createdAt time.Time) (Invite, error) {
	parsed, err := ParseInviteCode(code)
	if err != nil {
		return Invite{}, err
	}
	if apartmentID == "" {
		return Invite{}, ErrInvalidApartmentID
	}
	if createdBy == "" {
		return Invite{}, ErrInvalidUserID
	}
	role, err := InvitedRole(kind, inviter)
	if err != nil {
		return Invite{}, err
	}
	side, err := SideForRole(role)
	if err != nil {
		return Invite{}, err
	}
	if createdAt.IsZero() {
		return Invite{}, fmt.Errorf("%w: created_at", ErrInvalidInviteCode)
	}
	return Invite{
		Code:        parsed,
		ApartmentID: apartmentID,
		Kind:        kind,
		InvitedRole: role,
		InvitedSide: side,
		CreatedBy:   createdBy,
		CreatedAt:   createdAt.UTC(),
		ExpiresAt:   createdAt.UTC().Add(InviteTTL),
	}, nil
}

// Expired reports whether now is at or after expires_at. The link is valid
// during the 7×24h window and refused at the boundary (NFR-10).
func (i Invite) Expired(now time.Time) bool {
	return !now.Before(i.ExpiresAt)
}
