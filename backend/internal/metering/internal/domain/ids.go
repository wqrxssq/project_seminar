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
	// ErrInvalidMeterID is returned when a meter id is not a UUID.
	ErrInvalidMeterID = errors.New("invalid meter id")
	// ErrInvalidKind is returned when the meter kind is unknown.
	ErrInvalidKind = errors.New("invalid meter kind")
	// ErrInvalidName is returned when a custom meter has no name or the name is too long.
	ErrInvalidName = errors.New("invalid meter name")
	// ErrInvalidMonth is returned when the month is not YYYY-MM.
	ErrInvalidMonth = errors.New("invalid month")
	// ErrInvalidReadOn is returned when the reading date is not YYYY-MM-DD.
	ErrInvalidReadOn = errors.New("invalid read_on")
	// ErrInvalidValue is returned when the reading value is not a finite number.
	ErrInvalidValue = errors.New("invalid reading value")
	// ErrInvalidPhoto is returned when the photo intent is not JPEG or PNG up to 20 MB.
	ErrInvalidPhoto = errors.New("invalid photo")
	// ErrPhotoType is returned when the photo type is outside JPEG and PNG, including PDF.
	ErrPhotoType = errors.New("photo type rejected")
	// ErrPhotoTooLarge is returned when the photo is larger than 20 MB.
	ErrPhotoTooLarge = errors.New("photo too large")
	// ErrNotMember is returned when membership refuses access.
	ErrNotMember = errors.New("not a member")
	// ErrMeterNotFound is returned when the meter is missing from this apartment.
	ErrMeterNotFound = errors.New("meter not found")
	// ErrReadingNotFound is returned when the month has no committed reading.
	ErrReadingNotFound = errors.New("reading not found")
	// ErrCannotSubmit is returned when this role may not submit readings now.
	ErrCannotSubmit = errors.New("cannot submit reading")
	// ErrMediaUnavailable is returned when a photo reservation cannot be made.
	ErrMediaUnavailable = errors.New("media unavailable")
)

var (
	uuidRE  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	monthRE = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])$`)
	dateRE  = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])-(0[1-9]|[12]\d|3[01])$`)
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

// MeterID is issued by metering when a meter is added.
type MeterID string

// ParseMeterID accepts a UUID meter id.
func ParseMeterID(raw string) (MeterID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidMeterID
	}
	return MeterID(raw), nil
}

// ObjectID is issued by media for a reserved photo.
type ObjectID string

// ParseObjectID accepts a UUID object id.
func ParseObjectID(raw string) (ObjectID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidPhoto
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
