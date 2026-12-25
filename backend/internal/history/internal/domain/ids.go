package domain

import (
	"errors"
	"regexp"
	"time"
)

var (
	// ErrInvalidUserID is returned when a user id is not a UUID.
	ErrInvalidUserID = errors.New("invalid user id")
	// ErrInvalidApartmentID is returned when an apartment id is not a UUID.
	ErrInvalidApartmentID = errors.New("invalid apartment id")
	// ErrInvalidKind is returned when the feed kind is unknown.
	ErrInvalidKind = errors.New("invalid history kind")
	// ErrNotMember is returned when membership refuses access.
	ErrNotMember = errors.New("not a member")
	// ErrPremiumRequired is returned when the apartment feed is closed on base.
	ErrPremiumRequired = errors.New("premium required")
)

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

const (
	KindApplianceReplaced    Kind = "appliance_replaced"
	KindMaintenanceCompleted Kind = "maintenance_completed"
	KindPaymentSettled       Kind = "payment_settled"
)

// Kind is a HistoryEntry.kind value.
type Kind string

// ParseKind accepts the three feed kinds.
func ParseKind(raw string) (Kind, error) {
	switch Kind(raw) {
	case KindApplianceReplaced, KindMaintenanceCompleted, KindPaymentSettled:
		return Kind(raw), nil
	default:
		return "", ErrInvalidKind
	}
}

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

// EntryID is issued by history.
type EntryID string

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

// Entry is one stored feed row. Text is frozen at fact time.
type Entry struct {
	ID          EntryID
	ApartmentID ApartmentID
	Kind        Kind
	At          time.Time
	Text        string
	SourceKey   string
}

// ApplianceText is the stored replacement line.
func ApplianceText(name string) string {
	return "Замена техники: " + name
}

// MaintenanceText is the stored completion line.
func MaintenanceText(title string) string {
	return "Обслуживание: " + title
}

// PaymentText is the stored confirmation line.
func PaymentText(month string) string {
	return "Платёж " + month + " подтверждён"
}
