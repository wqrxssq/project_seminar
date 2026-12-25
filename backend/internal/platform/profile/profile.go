// Package profile reads APP_ENV and, in production, refuses to start a
// process that still carries compose draft secrets or stub debug flags
// (ADR 0018).
package profile

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
)

const (
	// Local is the default APP_ENV for the compose stack and unit tests.
	Local = "local"
	// Dev is an explicit development profile; draft secrets stay allowed.
	Dev = "dev"
	// Production is the non-dev profile: draft secrets and stub debug fail startup.
	Production = "production"
)

// Known compose draft values. They are public local credentials, not stand secrets.
const (
	draftOTPPepper   = "identity-otp-draft"
	draftS3AccessKey = "kvartirnik"
	draftS3SecretKey = "kvartirnik-draft" //nolint:gosec // draft compose secret, not a production credential
	draftJWTPrivate  = `-----BEGIN PRIVATE KEY-----
MC4CAQAwBQYDK2VwBCIEIBqeRehZy3Us9D43Fagm6Ofwr8KZFDFWoIlYY9jJjmS0
-----END PRIVATE KEY-----`
	draftJWTPublic = `-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAjESqgw0ql3rwyq/un4xpKNDNA5CNn+G0l2EDEbmDhyg=
-----END PUBLIC KEY-----`
)

var draftPostgresPasswords = map[string]struct{}{
	"identity-draft":     {},
	"billing-draft":      {},
	"membership-draft":   {},
	"passport-draft":     {},
	"metering-draft":     {},
	"payments-draft":     {},
	"documents-draft":    {},
	"calendar-draft":     {},
	"history-draft":      {},
	"media-draft":        {},
	"notification-draft": {},
	"content-draft":      {},
}

// Name returns APP_ENV. An empty value is Local so the compose stack keeps working
// without the variable.
func Name() (string, error) {
	raw := strings.TrimSpace(os.Getenv("APP_ENV"))
	if raw == "" {
		return Local, nil
	}
	switch raw {
	case Local, Dev, Production:
		return raw, nil
	default:
		return "", fmt.Errorf("APP_ENV %q is not local, dev, or production", raw)
	}
}

// Check refuses a production process that still uses draft secrets or stub debug.
// Local and dev skip the secret checks. The error names variables and never
// includes secret values.
func Check() error {
	name, err := Name()
	if err != nil {
		return err
	}
	if name != Production {
		return nil
	}
	return checkProduction()
}

func checkProduction() error {
	var errs []error
	errs = append(errs, stubDebugErrors()...)
	if isDraftPrivateKey(os.Getenv("JWT_PRIVATE_KEY")) {
		errs = append(errs, errors.New("JWT_PRIVATE_KEY is a draft compose key"))
	}
	if isDraftPublicKey(os.Getenv("JWT_PUBLIC_KEY")) {
		errs = append(errs, errors.New("JWT_PUBLIC_KEY is a draft compose key"))
	}
	if strings.TrimSpace(os.Getenv("OTP_PEPPER")) == draftOTPPepper {
		errs = append(errs, errors.New("OTP_PEPPER is a draft compose value"))
	}
	if strings.TrimSpace(os.Getenv("S3_ACCESS_KEY")) == draftS3AccessKey {
		errs = append(errs, errors.New("S3_ACCESS_KEY is a draft compose value"))
	}
	if strings.TrimSpace(os.Getenv("S3_SECRET_KEY")) == draftS3SecretKey {
		errs = append(errs, errors.New("S3_SECRET_KEY is a draft compose value"))
	}
	if isDraftPostgresPassword(os.Getenv("POSTGRES_PASSWORD")) {
		errs = append(errs, errors.New("POSTGRES_PASSWORD is a draft compose value"))
	}
	if password, ok := databasePassword(os.Getenv("DATABASE_URL")); ok && isDraftPostgresPassword(password) {
		errs = append(errs, errors.New("DATABASE_URL uses a draft Postgres password"))
	}
	return errors.Join(errs...)
}

func stubDebugErrors() []error {
	var errs []error
	for _, kv := range os.Environ() {
		key, value, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasSuffix(key, "_STUB_DEBUG") {
			continue
		}
		on, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s is not a boolean", key))
			continue
		}
		if on {
			errs = append(errs, fmt.Errorf("%s must be false in production", key))
		}
	}
	return errs
}

func isDraftPostgresPassword(password string) bool {
	_, ok := draftPostgresPasswords[strings.TrimSpace(password)]
	return ok
}

func databasePassword(dsn string) (string, bool) {
	if strings.TrimSpace(dsn) == "" {
		return "", false
	}
	// Same parser as postgres.Connect: URL, query password, and keyword DSNs.
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil || cfg.Password == "" {
		return "", false
	}
	return cfg.Password, true
}

func isDraftPrivateKey(pem string) bool {
	if strings.TrimSpace(pem) == "" {
		return false
	}
	got, err := accesstoken.ParsePrivateKey([]byte(pem))
	if err != nil {
		return false
	}
	want, err := accesstoken.ParsePrivateKey([]byte(draftJWTPrivate))
	if err != nil {
		return false
	}
	return bytes.Equal(got, want)
}

func isDraftPublicKey(pem string) bool {
	if strings.TrimSpace(pem) == "" {
		return false
	}
	got, err := accesstoken.ParsePublicKey([]byte(pem))
	if err != nil {
		return false
	}
	want, err := accesstoken.ParsePublicKey([]byte(draftJWTPublic))
	if err != nil {
		return false
	}
	return bytes.Equal(got, want)
}
