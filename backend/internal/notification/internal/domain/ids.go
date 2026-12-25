package domain

import (
	"errors"
	"regexp"
	"time"
	_ "time/tzdata" // scratch images have no zoneinfo; LoadLocation needs the embedded DB
)

var (
	// ErrInvalidUserID is returned when a user id is not a UUID.
	ErrInvalidUserID = errors.New("invalid user id")
	// ErrInvalidTaskID is returned when a task id is not a UUID.
	ErrInvalidTaskID = errors.New("invalid task id")
	// ErrInvalidType is returned when a push type is unknown.
	ErrInvalidType = errors.New("invalid push type")
	// ErrInvalidDate is returned when a calendar date is not YYYY-MM-DD.
	ErrInvalidDate = errors.New("invalid date")
	// ErrInvalidTimezone is returned when timezone is not an IANA name.
	ErrInvalidTimezone = errors.New("invalid timezone")
)

var (
	uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	dateRE = regexp.MustCompile(`^\d{4}-(0[1-9]|1[012])-(0[1-9]|[12]\d|3[01])$`)
)

// DefaultTimezone is used when the freshest device omitted a zone.
const DefaultTimezone = "UTC"

// UserID is the access-token subject.
type UserID string

// ParseUserID accepts a UUID subject.
func ParseUserID(raw string) (UserID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidUserID
	}
	return UserID(raw), nil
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

// ParseTimezone accepts an IANA name. Empty becomes UTC.
func ParseTimezone(raw string) (string, error) {
	if raw == "" {
		return DefaultTimezone, nil
	}
	if _, err := time.LoadLocation(raw); err != nil {
		return "", ErrInvalidTimezone
	}
	return raw, nil
}

// LocalDay is the calendar date of now in timezone (ADR 0012).
func LocalDay(now time.Time, timezone string) (Date, error) {
	zone, err := ParseTimezone(timezone)
	if err != nil {
		return "", err
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return "", ErrInvalidTimezone
	}
	return Date(now.In(loc).Format("2006-01-02")), nil
}
