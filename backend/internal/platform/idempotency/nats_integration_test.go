//go:build integration

package idempotency_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/natsx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/natstest"
)

func TestNATSCreateRejectsDuplicate(t *testing.T) {
	t.Parallel()
	url := natstest.New(t)
	conn, err := natsx.Connect(t.Context(), url, "idempotency-test")
	require.NoError(t, err)
	t.Cleanup(conn.Close)

	store, err := idempotency.OpenNATS(t.Context(), conn, 1)
	require.NoError(t, err)

	key := idempotency.StorageKey("user-1", "client-key")
	rec := idempotency.Record{Fingerprint: "abc", State: "in_progress"}
	require.NoError(t, store.Create(t.Context(), key, rec))
	err = store.Create(t.Context(), key, rec)
	require.ErrorIs(t, err, idempotency.ErrKeyExists)

	got, err := store.Get(t.Context(), key)
	require.NoError(t, err)
	assert.Equal(t, rec, got)

	done := idempotency.Record{Fingerprint: "abc", State: "done", Status: 501, Body: []byte(`{"ok":false}`)}
	require.NoError(t, store.Put(t.Context(), key, done))
	got, err = store.Get(t.Context(), key)
	require.NoError(t, err)
	assert.Equal(t, done, got)

	require.NoError(t, store.Delete(t.Context(), key))
	_, err = store.Get(t.Context(), key)
	require.ErrorIs(t, err, idempotency.ErrNotFound)
}
