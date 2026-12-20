package outbox_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
)

func TestDecodeEnvelope(t *testing.T) {
	t.Parallel()

	t.Run("valid", func(t *testing.T) {
		t.Parallel()
		env, err := outbox.DecodeEnvelope([]byte(`{"id":"11111111-1111-4111-8111-111111111111","type":"content.deck.ready","occurred_at":"2026-12-20T12:00:00Z","payload":{"n":1}}`))
		require.NoError(t, err)
		assert.Equal(t, "content.deck.ready", env.Type)
		assert.Equal(t, time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC), env.OccurredAt)
	})

	t.Run("missing type", func(t *testing.T) {
		t.Parallel()
		_, err := outbox.DecodeEnvelope([]byte(`{"id":"11111111-1111-4111-8111-111111111111"}`))
		require.Error(t, err)
	})
}
