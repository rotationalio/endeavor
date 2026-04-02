package tracing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// TestStartSpan_endWithNilError asserts SpanEnd sets OK status and no error events for a recording span.
func TestStartSpan_endWithNilError(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	_, _, end := tracing.StartSpan(context.Background(), tr, "operation")
	end("completed", nil)

	ended := sr.Ended()
	require.Len(t, ended, 1)
	st := ended[0].Status()
	require.Equal(t, codes.Ok, st.Code)
	require.Empty(t, ended[0].Events())
}

// TestStartSpan_endWithError asserts SpanEnd sets Error status, description from err, and RecordError events.
func TestStartSpan_endWithError(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	_, _, end := tracing.StartSpan(context.Background(), tr, "operation")
	testErr := errors.New("upstream failure")
	end("should be ignored", testErr)

	ended := sr.Ended()
	require.Len(t, ended, 1)
	st := ended[0].Status()
	require.Equal(t, codes.Error, st.Code)
	require.Equal(t, testErr.Error(), st.Description)
	require.NotEmpty(t, ended[0].Events(), "RecordError should add an event")
}

// TestStartSpan_endNeverSampledNoPanic ensures SpanEnd always calls span.End() even when the span is
// not recording (NeverSample), so callers never leak panics or skip required API usage.
func TestStartSpan_endNeverSampledNoPanic(t *testing.T) {
	tp := sdktrace.NewTracerProvider(sdktrace.WithSampler(sdktrace.NeverSample()))
	tr := tp.Tracer("test")

	_, span, end := tracing.StartSpan(context.Background(), tr, "operation")
	require.False(t, span.IsRecording())
	require.NotPanics(t, func() { end("ok", nil) })
	require.NotPanics(t, func() { end("ignored", errors.New("fail")) })
}

// TestAddEvent_recordsOnRecordingSpan asserts AddEvent attaches a named event with attributes to the active span.
func TestAddEvent_recordsOnRecordingSpan(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	ctx, span := tr.Start(context.Background(), "parent")
	tracing.AddSpanEvent(ctx, "milestone", attribute.String("k", "v"))
	span.End()

	ended := sr.Ended()
	require.Len(t, ended, 1)
	evs := ended[0].Events()
	require.Len(t, evs, 1)
	require.Equal(t, "milestone", evs[0].Name)
	require.Contains(t, evs[0].Attributes, attribute.String("k", "v"))
}
