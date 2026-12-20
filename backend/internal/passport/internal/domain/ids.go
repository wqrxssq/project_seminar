// Package domain holds passport values: apartment identity and lifecycle.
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
	// ErrInvalidRole is returned when the creating role is unknown.
	ErrInvalidRole = errors.New("invalid role")
	// ErrApartmentNotFound is returned when the apartment row is missing or not active.
	ErrApartmentNotFound = errors.New("apartment not found")
	// ErrNotMember is returned when membership refuses access.
	ErrNotMember = errors.New("not a member")
	// ErrApartmentLimit is returned when billing/membership refuse another apartment.
	ErrApartmentLimit = errors.New("apartment limit reached")
	// ErrAlreadyMember is returned when membership reports a conflicting claim.
	ErrAlreadyMember = errors.New("already a member")
	// ErrInvalidRoomID is returned when a room id is not a UUID.
	ErrInvalidRoomID = errors.New("invalid room id")
	// ErrInvalidApplianceID is returned when an appliance id is not a UUID.
	ErrInvalidApplianceID = errors.New("invalid appliance id")
	// ErrInvalidName is returned when a room or appliance name is empty or too long.
	ErrInvalidName = errors.New("invalid name")
	// ErrRoomNotFound is returned when the room is missing from this apartment.
	ErrRoomNotFound = errors.New("room not found")
	// ErrApplianceNotFound is returned when the appliance is missing from this apartment.
	ErrApplianceNotFound = errors.New("appliance not found")
)

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// UserID is the access-token subject.
type UserID string

// ParseUserID accepts a UUID subject.
func ParseUserID(raw string) (UserID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidUserID
	}
	return UserID(raw), nil
}

// ApartmentID is issued by passport at create time.
type ApartmentID string

// ParseApartmentID accepts a UUID apartment id.
func ParseApartmentID(raw string) (ApartmentID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidApartmentID
	}
	return ApartmentID(raw), nil
}

// Role is the caller's place in an apartment.
type Role string

const (
	RoleLandlord Role = "landlord"
	RoleTenant   Role = "tenant"
	RoleResident Role = "resident"
)

// RoomID is issued by passport when a room is added.
type RoomID string

// ParseRoomID accepts a UUID room id.
func ParseRoomID(raw string) (RoomID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidRoomID
	}
	return RoomID(raw), nil
}

// ApplianceID is issued by passport when an appliance is added.
type ApplianceID string

// ParseApplianceID accepts a UUID appliance id.
func ParseApplianceID(raw string) (ApplianceID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidApplianceID
	}
	return ApplianceID(raw), nil
}

// ParseRole accepts landlord, tenant, or resident.
func ParseRole(raw string) (Role, error) {
	switch Role(raw) {
	case RoleLandlord, RoleTenant, RoleResident:
		return Role(raw), nil
	default:
		return "", ErrInvalidRole
	}
}
