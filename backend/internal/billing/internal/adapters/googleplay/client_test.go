package googleplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/googleplay"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

func TestVerifyWithoutCredentialsIsUnavailable(t *testing.T) {
	t.Parallel()
	client := googleplay.New(googleplay.Config{})
	_, err := client.Verify(t.Context(), domain.StoreGooglePlay, "token-1")
	require.ErrorIs(t, err, domain.ErrStoreUnavailable)
}
