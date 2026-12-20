package domain

import (
	"errors"
	"regexp"
)

// ErrInvalidPhone is returned when a phone is not E.164.
var ErrInvalidPhone = errors.New("invalid phone")

// Phone is an E.164 number. It is the identity of a user.
type Phone string

// ITU-T E.164: plus, country code digit 1-9, then up to 14 more digits.
var phoneRE = regexp.MustCompile(`^\+[1-9]\d{7,14}$`)

// ParsePhone accepts the draft OpenAPI form, for example +79991234567.
func ParsePhone(raw string) (Phone, error) {
	if !phoneRE.MatchString(raw) {
		return "", ErrInvalidPhone
	}
	return Phone(raw), nil
}
