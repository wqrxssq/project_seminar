package httpserver

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPing(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	NewMux("passport", nil).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ping", http.NoBody))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))

	var got map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, map[string]string{"service": "passport", "status": "ok"}, got)
}

func TestNoOtherRoutesWithoutHandler(t *testing.T) {
	t.Parallel()
	h := NewMux("media", nil)
	tests := []struct {
		method string
		path   string
		want   int
	}{
		{http.MethodPost, "/ping", http.StatusMethodNotAllowed},
		{http.MethodPut, "/ping", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v1/apartments", http.StatusNotFound},
		{http.MethodGet, "/v1/stories", http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, http.NoBody))
			assert.Equal(t, tt.want, rec.Code)
		})
	}
}

func TestRoutesAreMounted(t *testing.T) {
	t.Parallel()
	routes := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	h := NewMux("content", routes)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/stories", http.NoBody))
	assert.Equal(t, http.StatusTeapot, rec.Code)

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ping", http.NoBody))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestListenAddr(t *testing.T) {
	t.Setenv("LISTEN_ADDR", "")
	assert.Equal(t, ":8080", ListenAddr())
	t.Setenv("LISTEN_ADDR", "127.0.0.1:9090")
	assert.Equal(t, "127.0.0.1:9090", ListenAddr())
}

func TestRunServesAndProbeSucceeds(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, slog.New(slog.DiscardHandler), Config{Service: "identity", Addr: addr})
	}()

	require.Eventually(t, func() bool { return Probe(t.Context(), addr) == nil }, 5*time.Second, 20*time.Millisecond)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
	assert.Error(t, Probe(t.Context(), addr))
}

func freeAddr(t *testing.T) string {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}
