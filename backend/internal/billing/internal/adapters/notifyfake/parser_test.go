package notifyfake_test

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/adapters/notifyfake"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/billing/internal/domain"
)

func TestFakeParserRequiresSecret(t *testing.T) {
	t.Parallel()
	parser := notifyfake.New("draft-secret")
	_, err := parser.Parse(t.Context(), domain.StoreAppStore, []byte(`{"signedPayload":"{}"}`), app.NotifyAuth{})
	require.ErrorIs(t, err, domain.ErrNotifyUnauthorized)

	_, err = parser.Parse(t.Context(), domain.StoreAppStore, []byte(`{"signedPayload":"{}"}`), app.NotifyAuth{Secret: "wrong"})
	require.ErrorIs(t, err, domain.ErrNotifyUnauthorized)
}

func TestFakeParserReadsAppleRenewAndRevoke(t *testing.T) {
	t.Parallel()
	parser := notifyfake.New("draft-secret")
	auth := app.NotifyAuth{Secret: "draft-secret"}

	renew, err := parser.Parse(t.Context(), domain.StoreAppStore, applePayload(t, "n-1", "DID_RENEW", "ok:one"), auth)
	require.NoError(t, err)
	assert.Equal(t, domain.Notification{ID: "n-1", Receipt: "ok:one", Action: domain.NotifyRenew}, renew)

	revoke, err := parser.Parse(t.Context(), domain.StoreAppStore, applePayload(t, "n-2", "REFUND", "ok:one"), auth)
	require.NoError(t, err)
	assert.Equal(t, domain.NotifyRevoke, revoke.Action)

	ignore, err := parser.Parse(t.Context(), domain.StoreAppStore, applePayload(t, "n-3", "DID_CHANGE_RENEWAL_STATUS", "ok:one"), auth)
	require.NoError(t, err)
	assert.Equal(t, domain.NotifyIgnore, ignore.Action)
}

func TestFakeParserReadsGoogleRenewAndRevoke(t *testing.T) {
	t.Parallel()
	parser := notifyfake.New("draft-secret")
	auth := app.NotifyAuth{Secret: "draft-secret"}

	renew, err := parser.Parse(t.Context(), domain.StoreGooglePlay, googlePayload(t, "m-1", 2, "ok:play"), auth)
	require.NoError(t, err)
	assert.Equal(t, domain.Notification{ID: "m-1", Receipt: "ok:play", Action: domain.NotifyRenew}, renew)

	revoke, err := parser.Parse(t.Context(), domain.StoreGooglePlay, googlePayload(t, "m-2", 13, "ok:play"), auth)
	require.NoError(t, err)
	assert.Equal(t, domain.NotifyRevoke, revoke.Action)
}

func applePayload(t *testing.T, id, kind, receipt string) []byte {
	t.Helper()
	inner, err := json.Marshal(map[string]any{
		"notificationUUID": id,
		"notificationType": kind,
		"receipt":          receipt,
	})
	require.NoError(t, err)
	body, err := json.Marshal(map[string]string{"signedPayload": string(inner)})
	require.NoError(t, err)
	return body
}

func googlePayload(t *testing.T, id string, kind int, token string) []byte {
	t.Helper()
	inner, err := json.Marshal(map[string]any{
		"subscriptionNotification": map[string]any{
			"notificationType": kind,
			"purchaseToken":    token,
		},
	})
	require.NoError(t, err)
	body, err := json.Marshal(map[string]any{
		"message": map[string]string{
			"messageId": id,
			"data":      base64.StdEncoding.EncodeToString(inner),
		},
	})
	require.NoError(t, err)
	return body
}
