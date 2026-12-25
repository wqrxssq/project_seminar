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
	// ErrInvalidDocumentID is returned when a document id is not a UUID.
	ErrInvalidDocumentID = errors.New("invalid document id")
	// ErrInvalidTitle is returned when the title is empty or too long.
	ErrInvalidTitle = errors.New("invalid title")
	// ErrInvalidType is returned when the document type is unknown.
	ErrInvalidType = errors.New("invalid document type")
	// ErrInvalidVisibility is returned when visibility is unknown.
	ErrInvalidVisibility = errors.New("invalid visibility")
	// ErrInvalidDate is returned when expires_on is not YYYY-MM-DD.
	ErrInvalidDate = errors.New("invalid date")
	// ErrInvalidFile is returned when the file intent is empty.
	ErrInvalidFile = errors.New("invalid file")
	// ErrFileType is returned when the file is not JPEG, PNG, or PDF.
	ErrFileType = errors.New("file type rejected")
	// ErrFileTooLarge is returned when the file is larger than 20 MB.
	ErrFileTooLarge = errors.New("file too large")
	// ErrNotMember is returned when membership refuses access.
	ErrNotMember = errors.New("not a member")
	// ErrDocumentNotFound is returned when the document is missing or hidden.
	ErrDocumentNotFound = errors.New("document not found")
	// ErrCannotDelete is returned when a tenant tries to delete another side's file.
	ErrCannotDelete = errors.New("cannot delete document")
	// ErrMediaUnavailable is returned when a file reservation cannot be made.
	ErrMediaUnavailable = errors.New("media unavailable")
)

var (
	uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	dateRE = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])-(0[1-9]|[12]\d|3[01])$`)
)

const maxTitleLen = 200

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

// DocumentID is issued by documents.
type DocumentID string

// ParseDocumentID accepts a UUID document id.
func ParseDocumentID(raw string) (DocumentID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidDocumentID
	}
	return DocumentID(raw), nil
}

// ObjectID is issued by media for a reserved file.
type ObjectID string

// ParseObjectID accepts a UUID object id.
func ParseObjectID(raw string) (ObjectID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidFile
	}
	return ObjectID(raw), nil
}

// Date is a calendar day YYYY-MM-DD.
type Date string

// ParseDate accepts YYYY-MM-DD. Empty means no expiry.
func ParseDate(raw string) (Date, error) {
	if raw == "" {
		return "", nil
	}
	if !dateRE.MatchString(raw) {
		return "", ErrInvalidDate
	}
	if _, err := time.Parse("2006-01-02", raw); err != nil {
		return "", ErrInvalidDate
	}
	return Date(raw), nil
}

// ParseTitle accepts a non-empty title up to 200 runes.
func ParseTitle(raw string) (string, error) {
	if raw == "" || len([]rune(raw)) > maxTitleLen {
		return "", ErrInvalidTitle
	}
	return raw, nil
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

// LandlordSide is true for landlord and resident.
func LandlordSide(role Role) bool {
	return role == RoleLandlord || role == RoleResident
}
