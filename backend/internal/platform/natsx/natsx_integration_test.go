//go:build integration

package natsx_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/natstest"
)

func TestPublishAndConsume(t *testing.T) {
	t.Parallel()
	url := natstest.New(t)
	conn, err := natsx.Connect(t.Context(), url, "natsx-test")
	require.NoError(t, err)
	t.Cleanup(conn.Close)

	require.NoError(t, conn.EnsureStreams(t.Context(), 1))

	got := make(chan natsx.Message, 1)
	stop, err := conn.Consume(t.Context(), "natsx-test", natsx.Subject("content.deck.ready"), func(_ context.Context, msg natsx.Message) error {
		got <- msg
		return nil
	})
	require.NoError(t, err)
	t.Cleanup(stop)

	require.NoError(t, conn.Publish(t.Context(), natsx.Subject("content.deck.ready"), []byte(`{"ok":true}`), "evt-1"))

	select {
	case msg := <-got:
		assert.Equal(t, []byte(`{"ok":true}`), msg.Data)
		assert.Equal(t, "evt-1", msg.ID)
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for JetStream delivery")
	}
}

func TestPublishDedupesByMsgID(t *testing.T) {
	t.Parallel()
	url := natstest.New(t)
	conn, err := natsx.Connect(t.Context(), url, "natsx-dedup")
	require.NoError(t, err)
	t.Cleanup(conn.Close)
	require.NoError(t, conn.EnsureStreams(t.Context(), 1))

	var n atomic.Int32
	stop, err := conn.Consume(t.Context(), "natsx-dedup", natsx.Subject("content.deck.ready"), func(_ context.Context, _ natsx.Message) error {
		n.Add(1)
		return nil
	})
	require.NoError(t, err)
	t.Cleanup(stop)

	subject := natsx.Subject("content.deck.ready")
	require.NoError(t, conn.Publish(t.Context(), subject, []byte(`{"n":1}`), "same-id"))
	require.NoError(t, conn.Publish(t.Context(), subject, []byte(`{"n":1}`), "same-id"))

	require.Eventually(t, func() bool { return n.Load() >= 1 }, 10*time.Second, 50*time.Millisecond)
	time.Sleep(300 * time.Millisecond)
	assert.Equal(t, int32(1), n.Load())
}
