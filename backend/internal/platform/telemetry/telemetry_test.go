package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/telemetry"
)

func TestSetupDefaultsToNoopExporter(t *testing.T) {
	t.Setenv("OTEL_TRACES_EXPORTER", "")
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT", "")

	shutdown, err := telemetry.Setup(t.Context(), "content")
	require.NoError(t, err)
	t.Cleanup(func() { _ = shutdown(context.Background()) })
}

func TestSetupRejectsUnknownExporter(t *testing.T) {
	t.Setenv("OTEL_TRACES_EXPORTER", "jaeger")

	_, err := telemetry.Setup(t.Context(), "content")
	require.Error(t, err)
	assert.ErrorContains(t, err, "OTEL_TRACES_EXPORTER")
}

func TestWrapLoggerAddsTraceAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	logger := telemetry.WrapLogger(slog.New(slog.NewJSONHandler(&buf, nil)).With("service", "content"))

	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr), sdktrace.WithSampler(sdktrace.AlwaysSample()))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })

	ctx, span := tp.Tracer("test").Start(t.Context(), "op")
	ctx = reqid.WithContext(ctx, "client-1")
	logger.InfoContext(ctx, "handled")
	span.End()

	var got map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	assert.Equal(t, "content", got["service"])
	assert.Equal(t, span.SpanContext().TraceID().String(), got["trace_id"])
	assert.Equal(t, span.SpanContext().SpanID().String(), got["span_id"])
	assert.Equal(t, "client-1", got["request_id"])
}

func TestWrapLoggerOmitsIDsWhenMissing(t *testing.T) {
	var buf bytes.Buffer
	logger := telemetry.WrapLogger(slog.New(slog.NewJSONHandler(&buf, nil)))
	logger.InfoContext(t.Context(), "idle")

	var got map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	_, hasTrace := got["trace_id"]
	_, hasSpan := got["span_id"]
	_, hasReq := got["request_id"]
	assert.False(t, hasTrace)
	assert.False(t, hasSpan)
	assert.False(t, hasReq)
}

func TestWrapLoggerKeepsAttrs(t *testing.T) {
	var buf bytes.Buffer
	logger := telemetry.WrapLogger(slog.New(slog.NewJSONHandler(&buf, nil))).With("job", "publish")
	logger.InfoContext(t.Context(), "tick")

	var got map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &got))
	assert.Equal(t, "publish", got["job"])
}

func TestSpanFromContextAfterSetup(t *testing.T) {
	t.Setenv("OTEL_TRACES_EXPORTER", "none")

	shutdown, err := telemetry.Setup(t.Context(), "api-gateway")
	require.NoError(t, err)
	t.Cleanup(func() { _ = shutdown(context.Background()) })

	_, span := otel.Tracer("test").Start(t.Context(), "boot")
	defer span.End()
	assert.True(t, span.SpanContext().IsValid())
}

func TestHTTPHandlerTracesRouteAndSkipsPing(t *testing.T) {
	sr := installRecorder(t)
	h := telemetry.HTTPHandler("api-gateway", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	ping := httptest.NewRecorder()
	h.ServeHTTP(ping, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ping", http.NoBody))
	require.Equal(t, http.StatusNoContent, ping.Code)
	assert.Empty(t, sr.Ended())

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/stories", http.NoBody))
	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Len(t, sr.Ended(), 1)
	assert.True(t, sr.Ended()[0].SpanContext().IsValid())
}

func TestHTTPHandlerContinuesTraceparent(t *testing.T) {
	sr := installRecorder(t)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	var seen trace.TraceID
	h := telemetry.HTTPHandler("api-gateway", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = trace.SpanContextFromContext(r.Context()).TraceID()
	}))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/stories", http.NoBody)
	req.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	h.ServeHTTP(httptest.NewRecorder(), req)

	require.Len(t, sr.Ended(), 1)
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", seen.String())
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", sr.Ended()[0].SpanContext().TraceID().String())
}

func installRecorder(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr), sdktrace.WithSampler(sdktrace.AlwaysSample()))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		otel.SetTracerProvider(prev)
	})
	return sr
}
