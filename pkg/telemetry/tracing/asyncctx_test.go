package tracing_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

func TestDetachContextForAsync_noTrace(t *testing.T) {
	out := tracing.DetachContextForAsync(context.Background())
	require.Equal(t, context.Background(), out)
}

func TestDetachContextForAsync_preservesSpanContext(t *testing.T) {
	sc := trace.SpanContextFromContext(trace.ContextWithSpanContext(
		context.Background(),
		trace.NewSpanContext(trace.SpanContextConfig{
			TraceID:    trace.TraceID{1},
			SpanID:     trace.SpanID{2},
			TraceFlags: trace.FlagsSampled,
		}),
	))
	parent := trace.ContextWithSpanContext(context.Background(), sc)
	out := tracing.DetachContextForAsync(parent)
	got := trace.SpanContextFromContext(out)
	require.True(t, got.IsValid())
	require.Equal(t, sc.TraceID(), got.TraceID())
	require.Equal(t, sc.SpanID(), got.SpanID())
}
