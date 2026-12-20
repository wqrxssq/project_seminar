//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestConnectTracesQuery(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr), sdktrace.WithSampler(sdktrace.AlwaysSample()))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		otel.SetTracerProvider(prev)
	})

	pool := pgtest.New(t, "content")
	ctx, span := tp.Tracer("test").Start(t.Context(), "query")
	var n int
	require.NoError(t, pool.QueryRow(ctx, "SELECT 1").Scan(&n))
	span.End()
	assert.Equal(t, 1, n)

	var found bool
	for _, ended := range sr.Ended() {
		if ended.Parent().TraceID() == span.SpanContext().TraceID() && ended.SpanContext().SpanID() != span.SpanContext().SpanID() {
			found = true
			break
		}
	}
	assert.True(t, found, "pgx query should create a child span")
}
