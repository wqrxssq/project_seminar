package httpserver_test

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
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/httpserver"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
)

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), method, path, http.NoBody))
	return rec
}

func TestPing(t *testing.T) {
	t.Parallel()
	rec := get(t, httpserver.NewMux("passport", nil), http.MethodGet, "/ping")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))

	var got map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, map[string]string{"service": "passport", "status": "ok"}, got)
	assert.True(t, reqid.Valid(rec.Header().Get(reqid.Header)))
}

func TestPingKeepsValidRequestID(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ping", http.NoBody)
	req.Header.Set(reqid.Header, "client-1")
	rec := httptest.NewRecorder()
	httpserver.NewMux("passport", nil).ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "client-1", rec.Header().Get(reqid.Header))
}

func TestNoOtherRoutesWithoutHandler(t *testing.T) {
	t.Parallel()
	h := httpserver.NewMux("media", nil)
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
			assert.Equal(t, tt.want, get(t, h, tt.method, tt.path).Code)
		})
	}
}

func TestWrapSeesPingMethodNotAllowed(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- httpserver.Run(ctx, slog.New(slog.DiscardHandler), httpserver.Config{
			Service: "api-gateway",
			Addr:    addr,
			Wrap: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("X-Wrapped", "1")
					next.ServeHTTP(w, r)
				})
			},
		})
	}()
	require.Eventually(t, func() bool { return httpserver.Probe(t.Context(), addr) == nil }, 5*time.Second, 20*time.Millisecond)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/ping", http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	assert.Equal(t, "1", resp.Header.Get("X-Wrapped"))

	cancel()
	require.NoError(t, <-done)
}

func TestRoutesAreMounted(t *testing.T) {
	t.Parallel()
	routes := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	h := httpserver.NewMux("content", routes)

	assert.Equal(t, http.StatusTeapot, get(t, h, http.MethodGet, "/v1/stories").Code)
	assert.Equal(t, http.StatusOK, get(t, h, http.MethodGet, "/ping").Code)
}

func TestPostPingStaysMethodNotAllowedWhenRoutesMounted(t *testing.T) {
	t.Parallel()
	routes := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	rec := get(t, httpserver.NewMux("api-gateway", routes), http.MethodPost, "/ping")

	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.Equal(t, "GET, HEAD", rec.Header().Get("Allow"))
}

func TestListenAddr(t *testing.T) {
	t.Setenv("LISTEN_ADDR", "")
	assert.Equal(t, ":8080", httpserver.ListenAddr())
	t.Setenv("LISTEN_ADDR", "127.0.0.1:9090")
	assert.Equal(t, "127.0.0.1:9090", httpserver.ListenAddr())
}

func TestRunServesAndProbeSucceeds(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- httpserver.Run(ctx, slog.New(slog.DiscardHandler), httpserver.Config{Service: "identity", Addr: addr})
	}()

	require.Eventually(t, func() bool { return httpserver.Probe(t.Context(), addr) == nil }, 5*time.Second, 20*time.Millisecond)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
	assert.Error(t, httpserver.Probe(t.Context(), addr))
}

func TestShutdownLetsInFlightRequestFinish(t *testing.T) {
	t.Parallel()
	addr := freeAddr(t)
	started := make(chan struct{})
	routes := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-time.After(300 * time.Millisecond):
			w.WriteHeader(http.StatusNoContent)
		case <-r.Context().Done():
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- httpserver.Run(ctx, slog.New(slog.DiscardHandler), httpserver.Config{Service: "content", Addr: addr, Routes: routes})
	}()
	require.Eventually(t, func() bool { return httpserver.Probe(t.Context(), addr) == nil }, 5*time.Second, 20*time.Millisecond)

	status := make(chan int, 1)
	go func() {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/slow", http.NoBody)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			status <- 0
			return
		}
		_ = resp.Body.Close()
		status <- resp.StatusCode
	}()
	<-started
	cancel()

	assert.Equal(t, http.StatusNoContent, <-status)
	require.NoError(t, <-done)
}

func TestRunTracesDomainRoute(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr), sdktrace.WithSampler(sdktrace.AlwaysSample()))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		otel.SetTracerProvider(prev)
	})

	addr := freeAddr(t)
	routes := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- httpserver.Run(ctx, slog.New(slog.DiscardHandler), httpserver.Config{
			Service: "api-gateway",
			Addr:    addr,
			Routes:  routes,
		})
	}()
	require.Eventually(t, func() bool { return httpserver.Probe(t.Context(), addr) == nil }, 5*time.Second, 20*time.Millisecond)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+"/v1/stories", http.NoBody)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	require.Eventually(t, func() bool { return len(sr.Ended()) == 1 }, 2*time.Second, 10*time.Millisecond)
	assert.True(t, sr.Ended()[0].SpanContext().IsValid())

	cancel()
	require.NoError(t, <-done)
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
