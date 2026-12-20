package app

import (
	"context"
	"fmt"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

// IssueAccessToken signs a stub access JWT. User records are not stored yet.
type IssueAccessToken struct {
	issuer TokenIssuer
}

func NewIssueAccessToken(issuer TokenIssuer) *IssueAccessToken {
	return &IssueAccessToken{issuer: issuer}
}

// Handle returns a compact access token and its lifetime in seconds.
func (uc *IssueAccessToken) Handle(_ context.Context, rawUserID string) (string, int, error) {
	userID, err := domain.ParseUserID(rawUserID)
	if err != nil {
		return "", 0, err
	}
	token, expiresIn, err := uc.issuer.Issue(userID)
	if err != nil {
		return "", 0, fmt.Errorf("issue access token: %w", err)
	}
	return token, expiresIn, nil
}
