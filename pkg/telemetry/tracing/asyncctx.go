package tracing

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// DetachContextForAsync returns a context suitable for asynchronous work (e.g. radish
// WithContext): it has no deadline or cancellation from producer, but carries the
// producer's trace.SpanContext when valid so child spans stay in the same trace.
func DetachContextForAsync(producer context.Context) context.Context {
	sc := trace.SpanContextFromContext(producer)
	if !sc.IsValid() {
		return context.Background()
	}
	return trace.ContextWithSpanContext(context.Background(), sc)
}
