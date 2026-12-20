package idempotency_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/idempotency"
)

func TestMiddlewareReplaysSameKeyAndBody(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	handler := idempotency.Middleware(idempotency.NewMemory(), nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read", http.StatusInternalServerError)
			return
		}
		if string(body) != `{"role":"resident"}` {
			http.Error(w, "body", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte(`{"error":{"code":"not_implemented","message":"not implemented"}}`))
	}))

	first := post(t, handler, "key-1", `{"role":"resident"}`)
	second := post(t, handler, "key-1", `{"role":"resident"}`)

	require.Equal(t, http.StatusNotImplemented, first.Code)
	require.Equal(t, http.StatusNotImplemented, second.Code)
	assert.Equal(t, first.Body.String(), second.Body.String())
	assert.Equal(t, int32(1), calls.Load())
}

func TestMiddlewareRejectsSameKeyDifferentBody(t *testing.T) {
	t.Parallel()
	handler := idempotency.Middleware(idempotency.NewMemory(), nil, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte(`{"error":{"code":"not_implemented","message":"not implemented"}}`))
	}))

	first := post(t, handler, "key-2", `{"role":"resident"}`)
	require.Equal(t, http.StatusNotImplemented, first.Code)

	second := post(t, handler, "key-2", `{"role":"landlord"}`)
	require.Equal(t, http.StatusUnprocessableEntity, second.Code)
	assert.Equal(t, "idempotency_key_reused", errorCode(t, second))
}

func TestMiddlewareConflictWhileInProgress(t *testing.T) {
	t.Parallel()
	started := make(chan struct{})
	release := make(chan struct{})
	handler := idempotency.Middleware(idempotency.NewMemory(), nil, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusNotImplemented)
	}))

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		done <- post(t, handler, "key-3", `{"role":"resident"}`)
	}()
	<-started

	conflict := post(t, handler, "key-3", `{"role":"resident"}`)
	require.Equal(t, http.StatusConflict, conflict.Code)
	assert.Equal(t, "idempotency_in_progress", errorCode(t, conflict))

	close(release)
	first := <-done
	assert.Equal(t, http.StatusNotImplemented, first.Code)
}

func TestMiddlewareSkipsGETAndMissingKey(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	handler := idempotency.Middleware(idempotency.NewMemory(), nil, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))

	get := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/stories", http.NoBody)
	get.Header.Set(idempotency.Header, "key-get")
	getRec := httptest.NewRecorder()
	handler.ServeHTTP(getRec, get)
	assert.Equal(t, http.StatusNoContent, getRec.Code)

	missing := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/apartments", bytes.NewReader([]byte(`{}`)))
	missingRec := httptest.NewRecorder()
	handler.ServeHTTP(missingRec, missing)
	assert.Equal(t, http.StatusNoContent, missingRec.Code)
	assert.Equal(t, int32(2), calls.Load())
}

func post(t *testing.T, handler http.Handler, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/apartments", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(idempotency.Header, key)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	errObj, ok := body["error"].(map[string]any)
	require.True(t, ok)
	code, _ := errObj["code"].(string)
	return code
}
