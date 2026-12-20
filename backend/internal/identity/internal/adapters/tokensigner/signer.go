// Package tokensigner signs access JWTs with the identity private key.
package tokensigner

import (
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/accesstoken"
)

var _ app.TokenIssuer = (*Signer)(nil)

// Signer adapts platform/accesstoken to the identity port.
type Signer struct {
	inner *accesstoken.Signer
}

func New(inner *accesstoken.Signer) *Signer {
	return &Signer{inner: inner}
}

func (s *Signer) Issue(userID domain.UserID) (string, int, error) {
	token, expiresIn, err := s.inner.Issue(string(userID))
	if err != nil {
		return "", 0, fmt.Errorf("sign access token: %w", err)
	}
	return token, expiresIn, nil
}

func (s *Signer) IssueSession(userID domain.UserID, sessionID domain.SessionID) (string, int, error) {
	token, expiresIn, err := s.inner.IssueSession(string(userID), string(sessionID))
	if err != nil {
		return "", 0, fmt.Errorf("sign session access token: %w", err)
	}
	return token, expiresIn, nil
}
