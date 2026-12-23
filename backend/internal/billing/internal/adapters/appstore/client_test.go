package appstore_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/appstore"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

func TestVerifyWithoutCredentialsIsUnavailable(t *testing.T) {
	t.Parallel()
	client := appstore.New(appstore.Config{})
	_, err := client.Verify(t.Context(), domain.StoreAppStore, "txn-1")
	require.ErrorIs(t, err, domain.ErrStoreUnavailable)
}
