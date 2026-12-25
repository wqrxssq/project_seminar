package profile_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/profile"
)

const (
	draftPrivatePEM = `-----BEGIN PRIVATE KEY-----
MC4CAQAwBQYDK2VwBCIEIBqeRehZy3Us9D43Fagm6Ofwr8KZFDFWoIlYY9jJjmS0
-----END PRIVATE KEY-----
`
	draftPublicPEM = `-----BEGIN PUBLIC KEY-----
MCowBQYDK2VwAyEAjESqgw0ql3rwyq/un4xpKNDNA5CNn+G0l2EDEbmDhyg=
-----END PUBLIC KEY-----
`
	draftDatabaseURL = "postgres://identity:identity-draft@identity-db:5432/identity?sslmode=disable"
)

func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "")
	t.Setenv("JWT_PRIVATE_KEY", "")
	t.Setenv("JWT_PUBLIC_KEY", "")
	t.Setenv("OTP_PEPPER", "")
	t.Setenv("S3_ACCESS_KEY", "")
	t.Setenv("S3_SECRET_KEY", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("BILLING_STUB_DEBUG", "false")
	t.Setenv("MEMBERSHIP_STUB_DEBUG", "false")
	t.Setenv("CALENDAR_STUB_DEBUG", "false")
	t.Setenv("NOTIFICATION_STUB_DEBUG", "false")
}

func setDraftSecrets(t *testing.T) {
	t.Helper()
	t.Setenv("JWT_PRIVATE_KEY", draftPrivatePEM)
	t.Setenv("JWT_PUBLIC_KEY", draftPublicPEM)
	t.Setenv("OTP_PEPPER", "identity-otp-draft")
	t.Setenv("S3_ACCESS_KEY", "kvartirnik")
	t.Setenv("S3_SECRET_KEY", "kvartirnik-draft")
	t.Setenv("DATABASE_URL", draftDatabaseURL)
	t.Setenv("BILLING_STUB_DEBUG", "true")
	t.Setenv("MEMBERSHIP_STUB_DEBUG", "true")
	t.Setenv("CALENDAR_STUB_DEBUG", "true")
	t.Setenv("NOTIFICATION_STUB_DEBUG", "true")
}

func TestNameDefaultsToLocal(t *testing.T) {
	isolate(t)
	got, err := profile.Name()
	require.NoError(t, err)
	assert.Equal(t, profile.Local, got)
}

func TestNameRejectsUnknown(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV", "staging")
	_, err := profile.Name()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_ENV")
}

func TestCheckAllowsDraftSecretsInLocalAndDev(t *testing.T) {
	for _, envName := range []string{"", profile.Local, profile.Dev} {
		t.Run(envName, func(t *testing.T) {
			isolate(t)
			t.Setenv("APP_ENV", envName)
			setDraftSecrets(t)
			require.NoError(t, profile.Check())
		})
	}
}

func TestCheckRejectsDraftSecretsInProduction(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV", profile.Production)
	setDraftSecrets(t)

	err := profile.Check()
	require.Error(t, err)
	msg := err.Error()
	assert.Contains(t, msg, "JWT_PRIVATE_KEY")
	assert.Contains(t, msg, "JWT_PUBLIC_KEY")
	assert.Contains(t, msg, "OTP_PEPPER")
	assert.Contains(t, msg, "S3_ACCESS_KEY")
	assert.Contains(t, msg, "S3_SECRET_KEY")
	assert.Contains(t, msg, "DATABASE_URL")
	assert.Contains(t, msg, "BILLING_STUB_DEBUG")
	assert.NotContains(t, msg, "identity-otp-draft")
	assert.NotContains(t, msg, "kvartirnik-draft")
	assert.NotContains(t, msg, "identity-draft")
	assert.NotContains(t, msg, "MC4CAQAwBQYDK2Vw")
}

func TestCheckRejectsStubDebugInProduction(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV", profile.Production)
	t.Setenv("CALENDAR_STUB_DEBUG", "true")

	err := profile.Check()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "CALENDAR_STUB_DEBUG")
}

func TestCheckAllowsUniqueSecretsInProduction(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV", profile.Production)
	privPEM, pubPEM := uniqueJWT(t)
	t.Setenv("JWT_PRIVATE_KEY", privPEM)
	t.Setenv("JWT_PUBLIC_KEY", pubPEM)
	t.Setenv("OTP_PEPPER", "stand-otp-pepper")
	t.Setenv("S3_ACCESS_KEY", "stand-s3-access")
	t.Setenv("S3_SECRET_KEY", "stand-s3-secret")
	t.Setenv("DATABASE_URL", "postgres://identity:stand-db-secret@db:5432/identity?sslmode=disable")

	require.NoError(t, profile.Check())
}

func TestCheckRejectsUnknownEnvEvenWithDrafts(t *testing.T) {
	isolate(t)
	t.Setenv("APP_ENV", "prod")
	setDraftSecrets(t)
	err := profile.Check()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_ENV")
}

func uniqueJWT(t *testing.T) (string, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	pkcs8, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	pkix, err := x509.MarshalPKIXPublicKey(pub)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pkix}))
}
