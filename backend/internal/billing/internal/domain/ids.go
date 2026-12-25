// Package domain holds billing values: plan, store receipt, and payer rules.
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
	// ErrInvalidStore is returned when the store is not App Store or Google Play.
	ErrInvalidStore = errors.New("invalid store")
	// ErrInvalidReceipt is returned when the receipt payload is empty.
	ErrInvalidReceipt = errors.New("invalid receipt")
	// ErrInvalidPlan is returned when a stored plan is not base or premium.
	ErrInvalidPlan = errors.New("invalid plan")
	// ErrReceiptUsed is returned when the same store receipt was already granted.
	ErrReceiptUsed = errors.New("receipt already used")
	// ErrTenantCannotPurchase is returned when a tenant buys while a landlord is present.
	ErrTenantCannotPurchase = errors.New("tenant cannot purchase")
	// ErrStoreUnavailable is returned when the store adapter cannot verify a receipt.
	ErrStoreUnavailable = errors.New("store unavailable")
	// ErrNotifyUnauthorized is returned when a store notification fails authentication.
	ErrNotifyUnauthorized = errors.New("store notification unauthorized")
	// ErrInvalidNotification is returned when a store notification payload cannot be parsed.
	ErrInvalidNotification = errors.New("invalid store notification")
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

// ApartmentID is issued by passport. Billing only asks membership about it.
type ApartmentID string

// ParseApartmentID accepts a UUID apartment id.
func ParseApartmentID(raw string) (ApartmentID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidApartmentID
	}
	return ApartmentID(raw), nil
}
