// Package domain holds identity values. Phone login and sessions belong to R2.
package domain

import (
	"errors"
	"regexp"
)

// ErrInvalidUserID is returned when a user id is not a UUID.
var ErrInvalidUserID = errors.New("invalid user id")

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
