package telemetry_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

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
