package tracing_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// TestWrapHandlerWithSpanContext_nil ensures passing a nil inner handler returns nil,
// matching typical slog wrapper behavior and avoiding a useless no-op handler.
func TestWrapHandlerWithSpanContext_nil(t *testing.T) {
	require.Nil(t, tracing.WrapHandlerWithSpanContext(nil))
}

// TestWrapHandlerWithSpanContext_noSpan checks that when the context carries no valid
// OpenTelemetry span, the wrapped handler leaves the record unchanged (no trace_id or span_id).
func TestWrapHandlerWithSpanContext_noSpan(t *testing.T) {
	// Setup: capture JSON to a buffer, wrap the handler, log with a context that has no span.
	var buf bytes.Buffer
	inner := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	h := tracing.WrapHandlerWithSpanContext(inner)
	log := slog.New(h)
	log.InfoContext(context.Background(), "hello", slog.String("k", "v"))

	// Testing: payload should carry the message and custom attr but not trace correlation fields.
	var m map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &m))
	require.Equal(t, "hello", m["msg"])
	require.Equal(t, "v", m["k"])
	_, hasTrace := m["trace_id"]
	_, hasSpan := m["span_id"]
	require.False(t, hasTrace)
	require.False(t, hasSpan)
}

// TestWrapHandlerWithSpanContext_withSpan checks that a valid span on the context produces
// trace_id and span_id attributes (hex strings) on the log line alongside other fields.
func TestWrapHandlerWithSpanContext_withSpan(t *testing.T) {
	// Setup: fixed trace/span IDs on the context; wrapped JSON handler and one log line.
	tid, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	require.NoError(t, err)
	sid, err := trace.SpanIDFromHex("0102030405060708")
	require.NoError(t, err)
	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    tid,
		SpanID:     sid,
		TraceFlags: trace.FlagsSampled,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	var buf bytes.Buffer
	inner := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	h := tracing.WrapHandlerWithSpanContext(inner)
	log := slog.New(h)
	log.InfoContext(ctx, "hello", slog.String("k", "v"))

	// Testing: JSON must include the same message, custom attr, and OTEL hex IDs.
	var m map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &m))
	require.Equal(t, "hello", m["msg"])
	require.Equal(t, "v", m["k"])
	require.Equal(t, "0102030405060708090a0b0c0d0e0f10", m["trace_id"])
	require.Equal(t, "0102030405060708", m["span_id"])
}
