package domain

import (
	"errors"
	"regexp"
	"time"
)

const (
	// SignInCodeLength is the OTP length from ADR 0011.
	SignInCodeLength = 6
	// SignInCodeTTL is how long a dispatched code stays valid.
	SignInCodeTTL = 5 * time.Minute
	// SignInMaxAttempts is the number of wrong guesses that burn a code.
	SignInMaxAttempts = 5
	// SignInResendCooldown is the minimum gap between SMS sends to one phone.
	SignInResendCooldown = 60 * time.Second
	// SignInSendWindow is the interval that SignInMaxSends applies to.
	SignInSendWindow = 15 * time.Minute
	// SignInMaxSends is the send cap inside SignInSendWindow.
	SignInMaxSends = 5
)

// ErrInvalidSignInCode is returned when a code is not six decimal digits.
var ErrInvalidSignInCode = errors.New("invalid sign-in code")

// ErrSignInRejected is returned when a code is wrong, expired, reused, or locked.
var ErrSignInRejected = errors.New("sign-in rejected")

var signInCodeRE = regexp.MustCompile(`^\d{6}$`)

// ParseSignInCode accepts a six-digit OTP. Comparison with the stored hash
// happens in the use case.
func ParseSignInCode(raw string) (string, error) {
	if !signInCodeRE.MatchString(raw) {
		return "", ErrInvalidSignInCode
	}
	return raw, nil
}
