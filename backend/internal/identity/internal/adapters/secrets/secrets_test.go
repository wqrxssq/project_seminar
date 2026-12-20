package secrets_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/adapters/secrets"
	"github.com/wqrxssq/project_seminar/backend/internal/identity/internal/domain"
)

func TestHasherRoundTrip(t *testing.T) {
	t.Parallel()
	h := secrets.NewHasher("pepper")
	hash := h.Hash("+79991234567", "123456")
	assert.NotEqual(t, "123456", hash)
	assert.True(t, h.Equal("+79991234567", "123456", hash))
	assert.False(t, h.Equal("+79991234567", "000000", hash))
}

func TestGeneratorDrawsSixDigitsAndRefresh(t *testing.T) {
	t.Parallel()
	g := secrets.NewGenerator()
	code, err := g.SignInCode()
	require.NoError(t, err)
	_, err = domain.ParseSignInCode(code)
	require.NoError(t, err)

	plain, hash, err := g.RefreshToken()
	require.NoError(t, err)
	assert.NotEmpty(t, plain)
	assert.Equal(t, g.HashRefresh(plain), hash)
	assert.NotEqual(t, plain, hash)
}
