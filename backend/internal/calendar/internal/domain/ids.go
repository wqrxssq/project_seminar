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
	// ErrInvalidMeterID is returned when a meter id is not a UUID.
	ErrInvalidMeterID = errors.New("invalid meter id")
	// ErrInvalidTaskID is returned when a task id is not a UUID.
	ErrInvalidTaskID = errors.New("invalid task id")
	// ErrInvalidDocumentID is returned when a document id is not a UUID.
	ErrInvalidDocumentID = errors.New("invalid document id")
	// ErrInvalidMonth is returned when the month is not YYYY-MM.
	ErrInvalidMonth = errors.New("invalid month")
	// ErrInvalidDate is returned when a calendar date is not YYYY-MM-DD.
	ErrInvalidDate = errors.New("invalid date")
	// ErrInvalidTitle is returned when a maintenance title is empty or too long.
	ErrInvalidTitle = errors.New("invalid title")
	// ErrInvalidKind is returned when a task kind is unknown.
	ErrInvalidKind = errors.New("invalid task kind")
	// ErrNotMember is returned when membership refuses access.
	ErrNotMember = errors.New("not a member")
	// ErrApartmentNotFound is returned when the apartment id is unknown.
	ErrApartmentNotFound = errors.New("apartment not found")
	// ErrTaskNotFound is returned when the task id is unknown in this apartment.
	ErrTaskNotFound = errors.New("task not found")
	// ErrNotMaintenance is returned when completion is asked of another kind.
	ErrNotMaintenance = errors.New("not a maintenance task")
	// ErrTaskClosed is returned when the maintenance task is already closed.
	ErrTaskClosed = errors.New("task already closed")
)

var (
	uuidRE  = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	monthRE = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])$`)
	dateRE  = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])-(0[1-9]|[12]\d|3[01])$`)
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

// MeterID is issued by metering.
type MeterID string

// ParseMeterID accepts a UUID meter id.
func ParseMeterID(raw string) (MeterID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidMeterID
	}
	return MeterID(raw), nil
}

// TaskID is issued by calendar.
type TaskID string

// ParseTaskID accepts a UUID task id.
func ParseTaskID(raw string) (TaskID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidTaskID
	}
	return TaskID(raw), nil
}

// DocumentID is issued by documents. Calendar stores the reminder only.
type DocumentID string

// ParseDocumentID accepts a UUID document id.
func ParseDocumentID(raw string) (DocumentID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidDocumentID
	}
	return DocumentID(raw), nil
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

// Date is a calendar day YYYY-MM-DD.
type Date string

// ParseDate accepts YYYY-MM-DD.
func ParseDate(raw string) (Date, error) {
	if !dateRE.MatchString(raw) {
		return "", ErrInvalidDate
	}
	if _, err := time.Parse("2006-01-02", raw); err != nil {
		return "", ErrInvalidDate
	}
	return Date(raw), nil
}

// MonthOf returns the YYYY-MM prefix of a calendar date.
func MonthOf(day Date) Month {
	if len(day) < 7 {
		return ""
	}
	return Month(day[:7])
}

// LastDay is the last calendar day of month (ADR 0012).
func LastDay(month Month) (Date, error) {
	start, err := time.Parse("2006-01", string(month))
	if err != nil {
		return "", ErrInvalidMonth
	}
	last := start.AddDate(0, 1, -1)
	return Date(last.Format("2006-01-02")), nil
}

// ReminderDay is fourteen days before expiry (FR-15). Empty expiry yields empty.
func ReminderDay(expires Date) (Date, error) {
	if expires == "" {
		return "", nil
	}
	day, err := time.Parse("2006-01-02", string(expires))
	if err != nil {
		return "", ErrInvalidDate
	}
	return Date(day.AddDate(0, 0, -14).Format("2006-01-02")), nil
}

// ParseTitle accepts a non-empty maintenance title.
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

// Member is one current apartment participant.
type Member struct {
	UserID UserID
	Role   Role
}
