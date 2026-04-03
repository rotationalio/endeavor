// Package tracing provides small OpenTelemetry helpers: span start/end via [StartSpan]
// and [SpanEnd], [AddSpanEvent], Gin [HTTPHandlerSpanAttrs], endeavor.* keys
// ([EndeavorKey] and related in endeavor.go), [UlidAttrs] / [IdentifierAttrs] (endeavorattrs.go).
package tracing

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// SpanEnd completes a span from defer. okMsg is used only when err is nil; on error,
// status uses err.Error() only.
type SpanEnd func(okMsg string, err error)

// StartSpan starts a span named name using tr, applying optional span start options from
// go.opentelemetry.io/otel/trace (e.g. initial attributes). It returns the derived context,
// the span, and SpanEnd to call from defer with an OK message and the operation error.
func StartSpan(ctx context.Context, tr trace.Tracer, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span, SpanEnd) {
	ctx, span := tr.Start(ctx, name, opts...)
	end := func(okMsg string, err error) {
		if span.IsRecording() {
			if err != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			} else {
				span.SetStatus(codes.Ok, okMsg)
			}
		}
		span.End()
	}
	return ctx, span, end
}

// AddSpanEvent records a named event on the current span when it is recording; no-op otherwise.
func AddSpanEvent(ctx context.Context, name string, attrs ...attribute.KeyValue) {
	if s := trace.SpanFromContext(ctx); s.IsRecording() {
		s.AddEvent(name, trace.WithAttributes(attrs...))
	}
}
