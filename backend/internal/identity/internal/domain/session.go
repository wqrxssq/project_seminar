package domain

import (
	"errors"
	"time"
)

const (
	// RefreshTTL is how long a refresh token stays usable (ADR 0011).
	RefreshTTL = 30 * 24 * time.Hour
)

// ErrRefreshRejected is returned when a refresh token is unknown, expired,
// revoked, or reused after rotation.
var ErrRefreshRejected = errors.New("refresh rejected")

// ErrSessionNotFound is returned when logout names a session that is missing
// or belongs to another user.
var ErrSessionNotFound = errors.New("session not found")
