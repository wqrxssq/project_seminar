package accesstoken_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
)

const userID = "11111111-1111-4111-8111-111111111111"

func TestIssueAndParse(t *testing.T) {
	t.Parallel()
	signer, parser := pair(t)

	token, expiresIn, err := signer.Issue(userID)
	require.NoError(t, err)
	assert.Equal(t, 900, expiresIn)

	got, err := parser.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, userID, got)
}

func TestIssueSessionAndParseSession(t *testing.T) {
	t.Parallel()
	signer, parser := pair(t)
	sessionID := "22222222-2222-4222-8222-222222222222"

	token, expiresIn, err := signer.IssueSession(userID, sessionID)
	require.NoError(t, err)
	assert.Equal(t, 900, expiresIn)

	gotUser, gotSession, err := parser.ParseSession(token)
	require.NoError(t, err)
	assert.Equal(t, userID, gotUser)
	assert.Equal(t, sessionID, gotSession)

	stub, _, err := signer.Issue(userID)
	require.NoError(t, err)
	_, _, err = parser.ParseSession(stub)
	require.ErrorIs(t, err, accesstoken.ErrInvalidToken)
}

func TestIssueRejectsNonUUID(t *testing.T) {
	t.Parallel()
	signer, _ := pair(t)

	_, _, err := signer.Issue("not-a-uuid")
	require.ErrorIs(t, err, accesstoken.ErrInvalidUserID)
}

func TestParseRejectsWrongKey(t *testing.T) {
	t.Parallel()
	signer, _ := pair(t)
	_, other := pair(t)

	token, _, err := signer.Issue(userID)
	require.NoError(t, err)

	_, err = other.Parse(token)
	require.ErrorIs(t, err, accesstoken.ErrInvalidToken)
}

func TestParseRejectsNoneAlgorithm(t *testing.T) {
	t.Parallel()
	_, parser := pair(t)

	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payload, err := json.Marshal(map[string]any{
		"iss": accesstoken.Issuer,
		"sub": userID,
		"exp": time.Now().Add(time.Hour).Unix(),
		"iat": time.Now().Unix(),
	})
	require.NoError(t, err)
	raw := header + "." + base64.RawURLEncoding.EncodeToString(payload) + "."

	_, err = parser.Parse(raw)
	require.ErrorIs(t, err, accesstoken.ErrInvalidToken)
}

func TestParseRejectsExpired(t *testing.T) {
	t.Parallel()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	parser := accesstoken.NewParser(pub)

	past := time.Now().Add(-accesstoken.TTL - time.Minute)
	claims := jwt.RegisteredClaims{
		Issuer:    accesstoken.Issuer,
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(past),
		ExpiresAt: jwt.NewNumericDate(past.Add(accesstoken.TTL)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	signed, err := token.SignedString(priv)
	require.NoError(t, err)

	_, err = parser.Parse(signed)
	require.ErrorIs(t, err, accesstoken.ErrInvalidToken)
}

func TestParseRejectsEmpty(t *testing.T) {
	t.Parallel()
	_, parser := pair(t)

	_, err := parser.Parse("")
	require.ErrorIs(t, err, accesstoken.ErrInvalidToken)
}

func TestParsePEMRoundTrip(t *testing.T) {
	t.Parallel()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	privPEM, pubPEM := pemPair(t, priv)
	gotPriv, err := accesstoken.ParsePrivateKey(privPEM)
	require.NoError(t, err)
	gotPub, err := accesstoken.ParsePublicKey(pubPEM)
	require.NoError(t, err)

	token, _, err := accesstoken.NewSigner(gotPriv).Issue(userID)
	require.NoError(t, err)
	sub, err := accesstoken.NewParser(gotPub).Parse(token)
	require.NoError(t, err)
	assert.Equal(t, userID, sub)
}

func pair(t *testing.T) (*accesstoken.Signer, *accesstoken.Parser) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	return accesstoken.NewSigner(priv), accesstoken.NewParser(pub)
}

func pemPair(t *testing.T, priv ed25519.PrivateKey) ([]byte, []byte) {
	t.Helper()
	pkcs8, err := x509.MarshalPKCS8PrivateKey(priv)
	require.NoError(t, err)
	pub, ok := priv.Public().(ed25519.PublicKey)
	require.True(t, ok)
	pkix, err := x509.MarshalPKIXPublicKey(pub)
	require.NoError(t, err)
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}),
		pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pkix})
}
