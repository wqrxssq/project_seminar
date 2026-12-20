package app_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

type stubIssuer struct {
	token     string
	expiresIn int
	err       error
	got       domain.UserID
}

func (s *stubIssuer) Issue(userID domain.UserID) (string, int, error) {
	s.got = userID
	return s.token, s.expiresIn, s.err
}

func (s *stubIssuer) IssueSession(userID domain.UserID, _ domain.SessionID) (string, int, error) {
	return s.Issue(userID)
}

func TestIssueAccessToken(t *testing.T) {
	t.Parallel()
	issuer := &stubIssuer{token: "tok", expiresIn: 900}
	uc := app.NewIssueAccessToken(issuer)

	token, expiresIn, err := uc.Handle(t.Context(), "11111111-1111-4111-8111-111111111111")
	require.NoError(t, err)
	assert.Equal(t, "tok", token)
	assert.Equal(t, 900, expiresIn)
	assert.Equal(t, domain.UserID("11111111-1111-4111-8111-111111111111"), issuer.got)
}

func TestIssueAccessTokenRejectsBadUserID(t *testing.T) {
	t.Parallel()
	uc := app.NewIssueAccessToken(&stubIssuer{token: "tok", expiresIn: 900})

	_, _, err := uc.Handle(t.Context(), "nope")
	require.ErrorIs(t, err, domain.ErrInvalidUserID)
}

func TestIssueAccessTokenWrapsIssuerError(t *testing.T) {
	t.Parallel()
	uc := app.NewIssueAccessToken(&stubIssuer{err: errors.New("sign failed")})

	_, _, err := uc.Handle(t.Context(), "11111111-1111-4111-8111-111111111111")
	require.Error(t, err)
	assert.ErrorContains(t, err, "issue access token")
}
