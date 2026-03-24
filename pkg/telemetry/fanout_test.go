package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestFanOutHandler_Enabled_unionOfChildren checks Enabled is true if either child accepts the level,
// so the fanout does not drop records when sinks use different minimum levels.
func TestFanOutHandler_Enabled_unionOfChildren(t *testing.T) {
	primary := slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelInfo})
	secondary := slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug})
	f := &fanOutHandler{primary: primary, secondary: secondary}

	ctx := context.Background()
	require.True(t, f.Enabled(ctx, slog.LevelDebug), "secondary accepts debug")
	require.True(t, f.Enabled(ctx, slog.LevelInfo))
	// Finer than both handlers' configured minimums.
	require.False(t, f.Enabled(ctx, slog.LevelDebug-1))
}

// TestFanOutHandler_Handle_clonesRecordPerSink ensures Handle passes a separate Record clone to each
// child so both sinks see the full message and attributes (same JSON line from each handler).
func TestFanOutHandler_Handle_clonesRecordPerSink(t *testing.T) {
	var bufPrimary, bufSecondary bytes.Buffer
	primary := testJSONHandler(&bufPrimary, slog.LevelDebug)
	secondary := testJSONHandler(&bufSecondary, slog.LevelDebug)
	f := &fanOutHandler{primary: primary, secondary: secondary}

	ctx := context.Background()
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "hello", 0)
	r.AddAttrs(slog.String("k", "v"))
	require.NoError(t, f.Handle(ctx, r))

	linesP := jsonLines(&bufPrimary)
	linesS := jsonLines(&bufSecondary)
	require.Len(t, linesP, 1, "primary")
	require.Len(t, linesS, 1, "secondary")

	// Identical serialization ⇒ each handler got an equivalent record, not a shared/drained one.
	require.Equal(t, linesP[0], linesS[0])

	gotP := parseJSONLine(t, linesP[0])
	require.Equal(t, "hello", gotP["msg"])
	require.Equal(t, "v", gotP["k"])
	gotS := parseJSONLine(t, linesS[0])
	require.Equal(t, gotP, gotS)
}

// TestFanOutHandler_Handle_skipsDisabledChild checks Handle only invokes children whose Enabled
// is true for the record's level (primary at Warn skips Info).
func TestFanOutHandler_Handle_skipsDisabledChild(t *testing.T) {
	var bufPrimary, bufSecondary bytes.Buffer
	primary := testJSONHandler(&bufPrimary, slog.LevelWarn)
	secondary := testJSONHandler(&bufSecondary, slog.LevelDebug)
	f := &fanOutHandler{primary: primary, secondary: secondary}

	ctx := context.Background()
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "only-secondary", 0)
	require.NoError(t, f.Handle(ctx, r))

	require.Empty(t, jsonLines(&bufPrimary)) // primary JSON handler never wrote
	linesS := jsonLines(&bufSecondary)
	require.Len(t, linesS, 1)
	got := parseJSONLine(t, linesS[0])
	require.Equal(t, "only-secondary", got["msg"])
}

// TestFanOutHandler_WithAttrs_WithGroup verifies WithAttrs and WithGroup are applied to both
// underlying handlers and produce matching structured output on each sink.
func TestFanOutHandler_WithAttrs_WithGroup(t *testing.T) {
	var bufPrimary, bufSecondary bytes.Buffer
	primary := testJSONHandler(&bufPrimary, slog.LevelDebug)
	secondary := testJSONHandler(&bufSecondary, slog.LevelDebug)
	f2 := (&fanOutHandler{primary: primary, secondary: secondary}).
		WithAttrs([]slog.Attr{slog.String("a", "1")}).
		WithGroup("g")

	ctx := context.Background()
	r := slog.NewRecord(time.Now(), slog.LevelInfo, "m", 0)
	// Without record attrs, slog omits an empty "g" object; this attr nests under g in JSON.
	r.AddAttrs(slog.String("inside", "x"))
	require.NoError(t, f2.Handle(ctx, r))

	for _, name := range []string{"primary", "secondary"} {
		var lines []string
		if name == "primary" {
			lines = jsonLines(&bufPrimary)
		} else {
			lines = jsonLines(&bufSecondary)
		}
		require.Len(t, lines, 1, name)
		got := parseJSONLine(t, lines[0])
		require.Equal(t, "m", got["msg"], name) // builtins stay top-level
		require.Equal(t, "1", got["a"], name)   // handler-scoped attr
		g, ok := got["g"].(map[string]interface{})
		require.True(t, ok, "%s: expected group g", name)
		require.Equal(t, "x", g["inside"], name)
	}
}

// ===========================================================================
// Helpers
// ===========================================================================

// testJSONHandler is a JSON handler writing one object per line; strips time for byte-stable compares.
func testJSONHandler(buf *bytes.Buffer, level slog.Leveler) slog.Handler {
	return slog.NewJSONHandler(buf, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})
}

// parseJSONLine decodes one slog JSON line for field assertions.
func parseJSONLine(t *testing.T, line string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(line), &m))
	return m
}

// jsonLines splits buf into non-empty lines (one per handled record).
func jsonLines(buf *bytes.Buffer) []string {
	s := strings.TrimSpace(buf.String())
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
