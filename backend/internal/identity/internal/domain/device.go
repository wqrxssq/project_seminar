package domain

import (
	"errors"
	"time"
	_ "time/tzdata" // scratch images have no zoneinfo; LoadLocation needs the embedded DB
)

// Platform is the mobile OS that owns a push token.
type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
)

// ErrInvalidPlatform is returned when platform is not ios or android.
var ErrInvalidPlatform = errors.New("invalid platform")

// ErrInvalidPushToken is returned when the push token is empty.
var ErrInvalidPushToken = errors.New("invalid push token")

// ErrInvalidTimezone is returned when timezone is not an IANA name.
var ErrInvalidTimezone = errors.New("invalid timezone")

// DefaultTimezone is used when the client omits a device calendar zone.
const DefaultTimezone = "UTC"

// ParsePlatform accepts the OpenAPI enum.
func ParsePlatform(raw string) (Platform, error) {
	switch Platform(raw) {
	case PlatformIOS, PlatformAndroid:
		return Platform(raw), nil
	default:
		return "", ErrInvalidPlatform
	}
}

// ParsePushToken rejects an empty token. The store is opaque.
func ParsePushToken(raw string) (string, error) {
	if raw == "" {
		return "", ErrInvalidPushToken
	}
	return raw, nil
}

// ParseTimezone accepts an IANA name. Empty means the caller omitted the field.
func ParseTimezone(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	if _, err := time.LoadLocation(raw); err != nil {
		return "", ErrInvalidTimezone
	}
	return raw, nil
}
