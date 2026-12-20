// Package domain holds identity values and invariants for phone login.
package domain

import (
	"errors"
	"regexp"
)

// ErrInvalidUserID is returned when a user id is not a UUID.
var ErrInvalidUserID = errors.New("invalid user id")

// ErrInvalidSessionID is returned when a session id is not a UUID.
var ErrInvalidSessionID = errors.New("invalid session id")

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// UserID is the subject of an access token.
type UserID string

// ParseUserID accepts a UUID subject. Other formats cannot appear in a token.
func ParseUserID(raw string) (UserID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidUserID
	}
	return UserID(raw), nil
}

// SessionID identifies one login session. Product access tokens carry it as sid.
type SessionID string

// ParseSessionID accepts a UUID session id.
func ParseSessionID(raw string) (SessionID, error) {
	if !uuidRE.MatchString(raw) {
		return "", ErrInvalidSessionID
	}
	return SessionID(raw), nil
}
