package domain

import "errors"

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
