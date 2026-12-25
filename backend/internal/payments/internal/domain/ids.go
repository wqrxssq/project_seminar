package domain

import (
	"errors"
	"regexp"
)

var (
	// ErrInvalidUserID is returned when a user id is not a UUID.
	ErrInvalidUserID = errors.New("invalid user id")
	// ErrInvalidApartmentID is returned when an apartment id is not a UUID.
	ErrInvalidApartmentID = errors.New("invalid apartment id")
	// ErrInvalidMonth is returned when the month is not YYYY-MM.
	ErrInvalidMonth = errors.New("invalid month")
	// ErrInvalidFile is returned when the receipt intent is empty or oversized.
	ErrInvalidFile = errors.New("invalid file")
	// ErrFileType is returned when the receipt is not JPEG, PNG, or PDF.
	ErrFileType = errors.New("file type rejected")
	// ErrFileTooLarge is returned when the receipt is larger than 20 MB.
	ErrFileTooLarge = errors.New("file too large")
	// ErrNotMember is returned when membership refuses access.
	ErrNotMember = errors.New("not a member")
	// ErrCannotConfirm is returned when a tenant tries to close a two-sided month.
	ErrCannotConfirm = errors.New("cannot confirm payment")
	// ErrTwoSides is returned when submission is used while both sides exist.
	ErrTwoSides = errors.New("two sides must confirm")
	// ErrMediaUnavailable is returned when a receipt reservation cannot be made.
	ErrMediaUnavailable = errors.New("media unavailable")
)

var (
	uuidRE  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	monthRE = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])$`)
)

// UserID is the access-token subject.
type UserID string

// ParseUserID accepts a UUID subject.
func ParseUserID(raw string) (UserID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidUserID
	}
	return UserID(raw), nil
}

// ApartmentID is issued by passport.
type ApartmentID string

// ParseApartmentID accepts a UUID apartment id.
func ParseApartmentID(raw string) (ApartmentID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidApartmentID
	}
	return ApartmentID(raw), nil
}

// ObjectID is issued by media for a reserved receipt.
type ObjectID string

// ParseObjectID accepts a UUID object id.
func ParseObjectID(raw string) (ObjectID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidFile
	}
	return ObjectID(raw), nil
}

// Month is a calendar month YYYY-MM.
type Month string

// ParseMonth accepts YYYY-MM.
func ParseMonth(raw string) (Month, error) {
	if !monthRE.MatchString(raw) {
		return "", ErrInvalidMonth
	}
	return Month(raw), nil
}

// Role is the caller's place in an apartment.
type Role string

const (
	RoleLandlord Role = "landlord"
	RoleTenant   Role = "tenant"
	RoleResident Role = "resident"
)

// ParseRole accepts landlord, tenant, or resident.
func ParseRole(raw string) (Role, error) {
	switch Role(raw) {
	case RoleLandlord, RoleTenant, RoleResident:
		return Role(raw), nil
	default:
		return "", ErrNotMember
	}
}

// Member is one current apartment participant.
type Member struct {
	UserID UserID
	Role   Role
}

// LandlordSide is true for landlord and resident.
func LandlordSide(role Role) bool {
	return role == RoleLandlord || role == RoleResident
}
