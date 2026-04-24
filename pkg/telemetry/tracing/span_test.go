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
	"go.opentelemetry.io/otel/trace"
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

// TestRunInSpan_ok verifies the happy path: fn returns a value and nil error; the inner span ends
// with OK status and the closure’s return values are propagated unchanged.
func TestRunInSpan_ok(t *testing.T) {
	// Arrange: in-process tracer that records every span so we can inspect status after RunInSpan returns.
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	// Act: child span "inner" wraps a trivial fn that succeeds.
	v, err := tracing.RunInSpan(context.Background(), tr, "inner", "done", func(ctx context.Context) (int, error) {
		// ctx carries the inner span; we only assert behavior via the recorder, not SpanFromContext here.
		_ = ctx
		return 42, nil
	})

	// Assert: fn result and a single successful ended span.
	require.NoError(t, err)
	require.Equal(t, 42, v)

	ended := sr.Ended()
	require.Len(t, ended, 1)
	require.Equal(t, codes.Ok, ended[0].Status().Code)
}

// TestRunInSpan_error verifies that a non-nil error from fn is returned unchanged and the span
// records failure (Error status, description from err). The okMsg argument is ignored on error,
// matching [tracing.SpanEnd] semantics.
func TestRunInSpan_error(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	testErr := errors.New("boom")

	// Act: fn fails; RunInSpan must still end the span and surface the same error.
	v, err := tracing.RunInSpan(context.Background(), tr, "inner", "ignored", func(ctx context.Context) (int, error) {
		_ = ctx
		return 0, testErr
	})

	// Assert: zero value, error identity, and span status derived from err.
	require.ErrorIs(t, err, testErr)
	require.Zero(t, v)

	ended := sr.Ended()
	require.Len(t, ended, 1)

	st := ended[0].Status()
	require.Equal(t, codes.Error, st.Code)
	require.Equal(t, testErr.Error(), st.Description)
}

// TestRunInSpan_forwardsSpanStartOptions checks that optional [trace.SpanStartOption] values are
// passed through to [tracing.StartSpan] (initial attributes on the inner span) and that
// [tracing.AddSpanEvent] inside fn attaches to that same inner span.
func TestRunInSpan_forwardsSpanStartOptions(t *testing.T) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithSpanProcessor(sr),
	)
	tr := tp.Tracer("test")

	// Act: span start options + an event emitted from inside the closure’s context.
	_, err := tracing.RunInSpan(context.Background(), tr, "inner", "ok", func(ctx context.Context) (struct{}, error) {
		// Must be the RunInSpan child, not a parent span (there is no parent span in this test).
		tracing.AddSpanEvent(ctx, "inside", attribute.String("where", "fn"))
		return struct{}{}, nil
	}, trace.WithAttributes(attribute.String("outer", "attr")))
	require.NoError(t, err)

	// Assert: start attributes and the in-fn event both appear on the one ended span.
	ended := sr.Ended()
	require.Len(t, ended, 1)

	attrs := ended[0].Attributes()
	require.Contains(t, attrs, attribute.String("outer", "attr"))

	evs := ended[0].Events()
	require.Len(t, evs, 1)
	require.Equal(t, "inside", evs[0].Name)
}
