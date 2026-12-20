package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

func TestParsePhone(t *testing.T) {
	t.Parallel()
	tests := []struct {
		raw     string
		wantErr bool
	}{
		{"+79991234567", false},
		{"+12025550123", false},
		{"89991234567", true},
		{"+09991234567", true},
		{"+7999", true},
		{"", true},
		{"+79991234567 ", true},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()
			got, err := domain.ParsePhone(tt.raw)
			if tt.wantErr {
				require.ErrorIs(t, err, domain.ErrInvalidPhone)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, domain.Phone(tt.raw), got)
		})
	}
}

func TestParseSignInCode(t *testing.T) {
	t.Parallel()
	got, err := domain.ParseSignInCode("012345")
	require.NoError(t, err)
	assert.Equal(t, "012345", got)

	_, err = domain.ParseSignInCode("12345")
	require.ErrorIs(t, err, domain.ErrInvalidSignInCode)
	_, err = domain.ParseSignInCode("1234567")
	require.ErrorIs(t, err, domain.ErrInvalidSignInCode)
	_, err = domain.ParseSignInCode("12ab56")
	require.ErrorIs(t, err, domain.ErrInvalidSignInCode)
}

func TestParsePlatformAndPushToken(t *testing.T) {
	t.Parallel()
	got, err := domain.ParsePlatform("ios")
	require.NoError(t, err)
	assert.Equal(t, domain.PlatformIOS, got)

	_, err = domain.ParsePlatform("web")
	require.ErrorIs(t, err, domain.ErrInvalidPlatform)

	token, err := domain.ParsePushToken("abc")
	require.NoError(t, err)
	assert.Equal(t, "abc", token)
	_, err = domain.ParsePushToken("")
	require.ErrorIs(t, err, domain.ErrInvalidPushToken)
}

func TestParseSessionID(t *testing.T) {
	t.Parallel()
	got, err := domain.ParseSessionID("11111111-1111-4111-8111-111111111111")
	require.NoError(t, err)
	assert.Equal(t, domain.SessionID("11111111-1111-4111-8111-111111111111"), got)

	_, err = domain.ParseSessionID("nope")
	require.ErrorIs(t, err, domain.ErrInvalidSessionID)
}
