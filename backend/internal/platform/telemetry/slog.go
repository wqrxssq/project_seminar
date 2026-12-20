package telemetry

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"

	"github.com/wqrxssq/project_seminar/backend/internal/platform/reqid"
)

// WrapLogger returns a logger that adds trace_id, span_id and request_id
// from ctx when those values are present. Tokens and other secrets stay
// the caller's responsibility: this wrapper does not inspect log values.
func WrapLogger(logger *slog.Logger) *slog.Logger {
	return slog.New(&contextHandler{inner: logger.Handler()})
}

type contextHandler struct {
	inner slog.Handler
}

func (h *contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func (h *contextHandler) Handle(ctx context.Context, rec slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		rec.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	if id := reqid.FromContext(ctx); id != "" {
		rec.AddAttrs(slog.String("request_id", id))
	}
	return h.inner.Handle(ctx, rec) //nolint:wrapcheck // slog.Handler contract returns the inner error as-is
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{inner: h.inner.WithGroup(name)}
}
