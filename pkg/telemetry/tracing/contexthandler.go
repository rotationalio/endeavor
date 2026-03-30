package tracing

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

// spanContextHandler wraps a [slog.Handler] and adds trace_id and span_id to each
// record when [trace.SpanContextFromContext] is valid (sampled or not).
type spanContextHandler struct {
	next slog.Handler
}

// WrapHandlerWithSpanContext returns h wrapped so [slog.Handler.Handle] enriches
// records with trace_id and span_id from the context before delegating. When there
// is no valid span context, the record is passed through unchanged.
func WrapHandlerWithSpanContext(h slog.Handler) slog.Handler {
	if h == nil {
		return nil
	}
	return &spanContextHandler{next: h}
}

func (h *spanContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *spanContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.next.Handle(ctx, r)
}

func (h *spanContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &spanContextHandler{next: h.next.WithAttrs(attrs)}
}

func (h *spanContextHandler) WithGroup(name string) slog.Handler {
	return &spanContextHandler{next: h.next.WithGroup(name)}
}
