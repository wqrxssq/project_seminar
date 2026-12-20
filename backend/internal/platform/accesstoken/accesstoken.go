// Package accesstoken issues and verifies the access JWT. Identity signs
// with an Ed25519 private key; api-gateway checks the matching public key
// and does not call identity on the request (docs/c4.md).
package accesstoken

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// Issuer is the iss claim of every access token.
	Issuer = "kvartirnik"
	// TTL is the draft access-token lifetime from docs/c4.md.
	TTL = 15 * time.Minute
)

// ErrInvalidToken is returned when a token is missing, expired, or not signed
// by the expected key. Callers must not leak the wrapped parser error.
var ErrInvalidToken = errors.New("invalid access token")

// ErrInvalidUserID is returned when Issue is asked to sign a non-UUID subject.
var ErrInvalidUserID = errors.New("invalid user id")

// ErrInvalidSessionID is returned when IssueSession is asked to sign a non-UUID sid.
var ErrInvalidSessionID = errors.New("invalid session id")

type registeredClaims struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid,omitempty"`
}

// ParsePrivateKey reads a PEM Ed25519 private key.
func ParsePrivateKey(pem []byte) (ed25519.PrivateKey, error) {
	key, err := jwt.ParseEdPrivateKeyFromPEM(pem)
	if err != nil {
		return nil, fmt.Errorf("parse ed25519 private key: %w", err)
	}
	priv, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("parse ed25519 private key: unexpected type %T", key)
	}
	return priv, nil
}

// ParsePublicKey reads a PEM Ed25519 public key.
func ParsePublicKey(pem []byte) (ed25519.PublicKey, error) {
	key, err := jwt.ParseEdPublicKeyFromPEM(pem)
	if err != nil {
		return nil, fmt.Errorf("parse ed25519 public key: %w", err)
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("parse ed25519 public key: unexpected type %T", key)
	}
	return pub, nil
}

// Signer issues access tokens.
type Signer struct {
	key ed25519.PrivateKey
	now func() time.Time
}

// NewSigner signs with key. key must be a valid Ed25519 private key.
func NewSigner(key ed25519.PrivateKey) *Signer {
	return &Signer{key: key, now: time.Now}
}

// Issue returns a compact JWT for userID and the lifetime in seconds.
// Stub tokens omit sid; product login uses IssueSession.
func (s *Signer) Issue(userID string) (string, int, error) {
	return s.issue(userID, "")
}

// IssueSession signs an access token bound to sessionID (claim sid).
func (s *Signer) IssueSession(userID, sessionID string) (string, int, error) {
	if _, err := uuid.Parse(sessionID); err != nil {
		return "", 0, fmt.Errorf("%w: %s", ErrInvalidSessionID, sessionID)
	}
	return s.issue(userID, sessionID)
}

func (s *Signer) issue(userID, sessionID string) (string, int, error) {
	if _, err := uuid.Parse(userID); err != nil {
		return "", 0, fmt.Errorf("%w: %s", ErrInvalidUserID, userID)
	}
	now := s.now().UTC()
	claims := registeredClaims{
		Issuer:    Issuer,
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(TTL)),
		SessionID: sessionID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	signed, err := token.SignedString(s.key)
	if err != nil {
		return "", 0, fmt.Errorf("sign access token: %w", err)
	}
	return signed, int(TTL.Seconds()), nil
}

// Parser verifies access tokens.
type Parser struct {
	key ed25519.PublicKey
}

// NewParser verifies tokens signed by the matching private key.
func NewParser(key ed25519.PublicKey) *Parser {
	return &Parser{key: key}
}

// Parse returns the subject of a valid access token.
func (p *Parser) Parse(raw string) (string, error) {
	if raw == "" {
		return "", ErrInvalidToken
	}
	claims := registeredClaims{}
	token, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodEdDSA {
			return nil, ErrInvalidToken
		}
		return p.key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}), jwt.WithIssuer(Issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || token == nil || !token.Valid {
		return "", ErrInvalidToken
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return "", ErrInvalidToken
	}
	return claims.Subject, nil
}

// ParseSession returns the subject and sid of a product access token.
// Stub tokens without sid are rejected: logout needs the current session.
func (p *Parser) ParseSession(raw string) (string, string, error) {
	userID, err := p.Parse(raw)
	if err != nil {
		return "", "", err
	}
	claims := registeredClaims{}
	token, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodEdDSA {
			return nil, ErrInvalidToken
		}
		return p.key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}), jwt.WithIssuer(Issuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || token == nil || !token.Valid {
		return "", "", ErrInvalidToken
	}
	if _, err := uuid.Parse(claims.SessionID); err != nil {
		return "", "", ErrInvalidToken
	}
	return userID, claims.SessionID, nil
}
