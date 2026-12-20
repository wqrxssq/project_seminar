package idempotency_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
)

func TestFingerprintChangesWithBody(t *testing.T) {
	t.Parallel()
	a := idempotency.Fingerprint("POST", "/v1/apartments", "", []byte(`{"role":"resident"}`))
	b := idempotency.Fingerprint("POST", "/v1/apartments", "", []byte(`{"role":"landlord"}`))
	same := idempotency.Fingerprint("POST", "/v1/apartments", "", []byte(`{"role":"resident"}`))
	assert.Equal(t, a, same)
	assert.NotEqual(t, a, b)
}

func TestStorageKeyHidesRawHeader(t *testing.T) {
	t.Parallel()
	key := idempotency.StorageKey("user-1", "client-key")
	assert.Len(t, key, 64)
	assert.NotContains(t, key, "client-key")
	assert.NotEqual(t, key, idempotency.StorageKey("user-2", "client-key"))
}

func TestMemoryCreateRejectsDuplicate(t *testing.T) {
	t.Parallel()
	store := idempotency.NewMemory()
	rec := idempotency.Record{Fingerprint: "abc", State: "in_progress"}
	require.NoError(t, store.Create(t.Context(), "k", rec))
	err := store.Create(t.Context(), "k", rec)
	require.ErrorIs(t, err, idempotency.ErrKeyExists)

	got, err := store.Get(t.Context(), "k")
	require.NoError(t, err)
	assert.Equal(t, rec, got)

	require.NoError(t, store.Delete(t.Context(), "k"))
	_, err = store.Get(t.Context(), "k")
	require.ErrorIs(t, err, idempotency.ErrNotFound)
}

func TestUnsafeMethods(t *testing.T) {
	t.Parallel()
	assert.True(t, idempotency.Unsafe("POST"))
	assert.True(t, idempotency.Unsafe("PUT"))
	assert.False(t, idempotency.Unsafe("GET"))
}
