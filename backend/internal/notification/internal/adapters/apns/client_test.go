package apns_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/adapters/apns"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
)

func TestSendWithoutCredentialsDoesNotNeedNetwork(t *testing.T) {
	t.Parallel()
	err := apns.New(apns.Config{}).Send(t.Context(), app.Push{Token: "device", CollapseID: "c"})
	require.Error(t, err)
}
