//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/adapters/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/content/internal/app"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/inbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	platformpg "github.com/wqrxssq/project_seminar/backend/internal/platform/postgres"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/riverx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/natstest"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestAnnounceDeckPublishesAndInboxRecords(t *testing.T) {
	t.Parallel()
	pool := pgtest.New(t, "content")
	url := natstest.New(t)
	bus, err := natsx.Connect(t.Context(), url, "content-announce")
	require.NoError(t, err)
	t.Cleanup(bus.Close)
	require.NoError(t, bus.EnsureStreams(t.Context(), 1))

	tx := platformpg.NewTxManager(pool)
	store := outbox.NewStore(pool)
	box := inbox.NewStore(pool, tx)
	repo := postgres.NewRepository(pool)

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

	stop, err := bus.Consume(t.Context(), "content-deck-ready-test", natsx.Subject(app.EventDeckReady), func(ctx context.Context, msg natsx.Message) error {
		env, err := outbox.DecodeEnvelope(msg.Data)
		if err != nil {
			return err
		}
		id, err := uuid.Parse(env.ID)
		if err != nil {
			return err
		}
		return box.Process(ctx, id, env.Type, nil)
	})
	require.NoError(t, err)
	t.Cleanup(stop)

	uc := app.NewAnnounceDeck(repo, tx, postgres.NewAnnouncer(pool, store))
	require.NoError(t, uc.Handle(t.Context()))
	require.NoError(t, uc.Handle(t.Context()))

	require.Eventually(t, func() bool {
		var published *time.Time
		err := pool.QueryRow(t.Context(), `
			SELECT published_at FROM outbox WHERE event_type = $1`, app.EventDeckReady).Scan(&published)
		return err == nil && published != nil
	}, 15*time.Second, 50*time.Millisecond)

	require.Eventually(t, func() bool {
		var n int
		_ = pool.QueryRow(t.Context(), `SELECT count(*) FROM inbox`).Scan(&n)
		return n == 1
	}, 15*time.Second, 50*time.Millisecond)

	var outboxN, inboxN int
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT count(*) FROM outbox`).Scan(&outboxN))
	require.NoError(t, pool.QueryRow(t.Context(), `SELECT count(*) FROM inbox`).Scan(&inboxN))
	assert.Equal(t, 1, outboxN)
	assert.Equal(t, 1, inboxN)
}
