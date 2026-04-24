// Package tracing provides small OpenTelemetry helpers: span start/end via [StartSpan],
// [RunInSpan], and [SpanEnd], [AddSpanEvent], Gin [HTTPHandlerSpanAttrs], endeavor.* keys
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

// RunInSpan starts a child span named name, runs fn with its context, ends the
// span, and returns fn's results. opts are passed to StartSpan. If fn returns
// an error, the span is marked as error and the error is returned, otherwise
// the span is marked as OK with okMsg.
func RunInSpan[T any](ctx context.Context, tr trace.Tracer, name, okMsg string, fn func(context.Context) (T, error), opts ...trace.SpanStartOption) (T, error) {
	ctx, _, end := StartSpan(ctx, tr, name, opts...)
	v, err := fn(ctx)
	end(okMsg, err)
	return v, err
}
