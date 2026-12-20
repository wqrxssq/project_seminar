//go:build integration

package outbox_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/riverx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/natstest"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestAppendRollbackLeavesNoJob(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")
	tx := postgres.NewTxManager(pool)
	store := outbox.NewStore(pool)
	client, err := riverx.New(pool, nil, nil)
	require.NoError(t, err)
	store.SetClient(client)

	eventID := uuid.New()
	err = tx.WithinTx(t.Context(), func(ctx context.Context) error {
		if err := store.Append(ctx, outbox.Event{
			ID:      eventID,
			Type:    "content.deck.ready",
			Payload: json.RawMessage(`{"ids":["utilities"]}`),
		}); err != nil {
			return err
		}
		return context.Canceled
	})
	require.ErrorIs(t, err, context.Canceled)

	var outboxN, jobN int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM outbox WHERE id = $1", eventID).Scan(&outboxN))
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM river_job WHERE kind = 'publish_outbox'").Scan(&jobN))
	assert.Equal(t, 0, outboxN)
	assert.Equal(t, 0, jobN)
}

func TestPublisherAndInboxIdempotency(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")
	url := natstest.New(t)
	bus, err := natsx.Connect(t.Context(), url, "outbox-test")
	require.NoError(t, err)
	t.Cleanup(bus.Close)
	require.NoError(t, bus.EnsureStreams(t.Context(), 1))

	tx := postgres.NewTxManager(pool)
	store := outbox.NewStore(pool)
	inboxStore := inbox.NewStore(pool, tx)

	workers := river.NewWorkers()
	river.AddWorker(workers, outbox.NewPublishWorker(store, bus))
	river.AddWorker(workers, outbox.NewSweepWorker(store, bus))
	client, err := riverx.New(pool, workers, []*river.PeriodicJob{riverx.PeriodicSweep()})
	require.NoError(t, err)
	store.SetClient(client)
	require.NoError(t, client.Start(t.Context()))
	t.Cleanup(func() {
		stopCtx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Second)
		defer cancel()
		_ = client.Stop(stopCtx)
	})

	got := make(chan outbox.Envelope, 2)
	stop, err := bus.Consume(t.Context(), "outbox-inbox", natsx.Subject("content.deck.ready"), func(ctx context.Context, msg natsx.Message) error {
		env, err := outbox.DecodeEnvelope(msg.Data)
		if err != nil {
			return err
		}
		id, err := uuid.Parse(env.ID)
		if err != nil {
			return err
		}
		if err := inboxStore.Process(ctx, id, env.Type, nil); err != nil {
			return err
		}
		got <- env
		return nil
	})
	require.NoError(t, err)
	t.Cleanup(stop)

	eventID := uuid.New()
	err = tx.WithinTx(t.Context(), func(ctx context.Context) error {
		return store.Append(ctx, outbox.Event{
			ID:      eventID,
			Type:    "content.deck.ready",
			Payload: json.RawMessage(`{"ids":["utilities","electricity_modes","insurance","registration"]}`),
		})
	})
	require.NoError(t, err)

	select {
	case env := <-got:
		assert.Equal(t, eventID.String(), env.ID)
	case <-time.After(15 * time.Second):
		t.Fatal("timed out waiting for published event")
	}

	require.Eventually(t, func() bool {
		var published *time.Time
		err := pool.QueryRow(t.Context(), "SELECT published_at FROM outbox WHERE id = $1", eventID).Scan(&published)
		return err == nil && published != nil
	}, 10*time.Second, 50*time.Millisecond)

	require.NoError(t, bus.Publish(t.Context(), natsx.Subject("content.deck.ready"), mustEnvelope(t, eventID), "redeliver-"+eventID.String()))

	require.Eventually(t, func() bool {
		var n int
		_ = pool.QueryRow(t.Context(), "SELECT count(*) FROM inbox WHERE event_id = $1", eventID).Scan(&n)
		return n == 1
	}, 10*time.Second, 50*time.Millisecond)

	var inboxN int
	require.NoError(t, pool.QueryRow(t.Context(), "SELECT count(*) FROM inbox WHERE event_id = $1", eventID).Scan(&inboxN))
	assert.Equal(t, 1, inboxN)
}

func mustEnvelope(t *testing.T, id uuid.UUID) []byte {
	t.Helper()
	body, err := json.Marshal(outbox.Envelope{
		ID:         id.String(),
		Type:       "content.deck.ready",
		OccurredAt: time.Now().UTC(),
		Payload:    json.RawMessage(`{}`),
	})
	require.NoError(t, err)
	return body
}
