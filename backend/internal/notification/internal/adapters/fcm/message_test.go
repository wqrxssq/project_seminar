package fcm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/notification/internal/domain"
)

func TestMessageOmitsCollapseKeyAndTagsRetry(t *testing.T) {
	t.Parallel()
	msg := message(app.Push{
		Type: domain.TypePayments, CollapseID: "abcd", Token: "device",
	})
	require.NotNil(t, msg.Android)
	assert.Empty(t, msg.Android.CollapseKey)
	require.NotNil(t, msg.Android.Notification)
	assert.Equal(t, "abcd", msg.Android.Notification.Tag)
}
