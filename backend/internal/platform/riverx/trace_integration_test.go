//go:build integration

package riverx_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/outbox"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/riverx"
	"github.com/wqrxssq/project_seminar/backend/internal/platform/testkit/pgtest"
)

func TestInsertCreatesRiverSpan(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr), sdktrace.WithSampler(sdktrace.AlwaysSample()))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		_ = tp.Shutdown(context.Background())
		otel.SetTracerProvider(prev)
	})

	pool := pgtest.New(t, "content")
	client, err := riverx.New(pool, nil, nil)
	require.NoError(t, err)

	ctx, span := tp.Tracer("test").Start(t.Context(), "enqueue")
	_, err = client.Insert(ctx, outbox.SweepArgs{}, nil)
	span.End()
	require.NoError(t, err)

	var found bool
	for _, ended := range sr.Ended() {
		if ended.Name() == "river.insert_many" && ended.SpanContext().TraceID() == span.SpanContext().TraceID() {
			found = true
			break
		}
	}
	assert.True(t, found, "river insert should join the parent trace")
}
