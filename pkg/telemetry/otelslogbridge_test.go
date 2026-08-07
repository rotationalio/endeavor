package telemetry_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel/attribute"
	apilog "go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/global"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.rtnl.ai/x/rlog"
)

// sevOffset matches otelslog.Handler.convertRecord: OTEL severity aligns with slog.Level on a fixed offset.
const otelslogSevOffset = slog.Level(apilog.SeverityDebug) - slog.LevelDebug

// TestOtelslogBridgeRecordShape documents the slog → OTEL log mapping we depend on (severity, body,
// attributes) as implemented by otelslog.Handler, so upgrades to otelslog/OTEL stay safe to reason about.
//
// rlog names (TRACE/FATAL/PANIC) only apply when handlers use rlog.MergeWithCustomLevels; the otelslog
// bridge does not, so custom rlog levels use [slog.Level.String] for SeverityText (e.g. DEBUG-4, ERROR+4).
func TestOtelslogBridgeRecordShape(t *testing.T) {
	// Setup: in-memory OTEL pipeline so Handle → Emit reaches our exporter synchronously
	// (SimpleProcessor calls Export on the goroutine that logged).
	exp := &captureExporter{}
	provider := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewSimpleProcessor(exp)),
	)
	t.Cleanup(func() { _ = provider.Shutdown(context.Background()) })

	// otelslog.NewHandler uses global.GetLoggerProvider(); swap in our test provider for the test only.
	prev := global.GetLoggerProvider()
	global.SetLoggerProvider(provider)
	t.Cleanup(func() { global.SetLoggerProvider(prev) })

	// Logger name becomes the OTEL logger scope; records flow through the bridge into sdklog.Record.
	h := otelslog.NewHandler("telemetry-test")
	log := slog.New(h)

	// One row per rlog-relevant slog level plus a non-named level (ERROR+1). wantSev follows the bridge’s
	// numeric mapping; wantSevText is slog’s Level.String() (what otelslog sets, not rlog ReplaceAttr keys).
	tests := []struct {
		name        string
		level       slog.Level
		wantSev     apilog.Severity
		wantSevText string
	}{
		{
			name:        "trace",
			level:       rlog.LevelTrace,
			wantSev:     apilog.Severity(rlog.LevelTrace + otelslogSevOffset),
			wantSevText: "DEBUG-4",
		},
		{
			name:        "debug",
			level:       slog.LevelDebug,
			wantSev:     apilog.SeverityDebug,
			wantSevText: "DEBUG",
		},
		{
			name:        "info",
			level:       slog.LevelInfo,
			wantSev:     apilog.SeverityInfo,
			wantSevText: "INFO",
		},
		{
			name:        "warn",
			level:       slog.LevelWarn,
			wantSev:     apilog.SeverityWarn,
			wantSevText: "WARN",
		},
		{
			name:        "error",
			level:       slog.LevelError,
			wantSev:     apilog.SeverityError,
			wantSevText: "ERROR",
		},
		{
			name:        "fatal",
			level:       rlog.LevelFatal,
			wantSev:     apilog.Severity(rlog.LevelFatal + otelslogSevOffset),
			wantSevText: "ERROR+4",
		},
		{
			name:        "panic",
			level:       rlog.LevelPanic,
			wantSev:     apilog.Severity(rlog.LevelPanic + otelslogSevOffset),
			wantSevText: "ERROR+8",
		},
		{
			name:        "between_named_levels",
			level:       slog.LevelError + 1,
			wantSev:     apilog.Severity(slog.LevelError + 1 + otelslogSevOffset),
			wantSevText: "ERROR+1",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Shared exporter: clear between subtests so each case sees exactly one record.
			exp.reset()

			// Log a record with structured args that become OTEL attributes.
			args := []any{slog.String("widget_id", "w-1"), slog.Int("temp_c", 42)}
			log.Log(context.Background(), tc.level, "widget warmed up", args...)

			// One record: SimpleProcessor calls Export synchronously, so one slog line yields one sdklog.Record.
			recs := exp.snapshot()
			require.Len(t, recs, 1, "expected exactly one exported log record")

			// Level mapping: slog Warn → OTEL severity enum and text (exact text can vary by OTEL version).
			r := recs[0]
			require.Equal(t, tc.wantSev, r.Severity())
			require.Equal(t, tc.wantSevText, r.SeverityText())

			// Plain message becomes a string body (same for every level).
			require.Equal(t, "widget warmed up", r.Body().AsString())

			// Structured args become OTEL attributes.
			var keys []string
			r.WalkAttributes(func(kv attribute.KeyValue) bool {
				keys = append(keys, string(kv.Key))
				return true
			})
			require.Contains(t, keys, "widget_id")
			require.Contains(t, keys, "temp_c")
		})
	}
}

// ===========================================================================
// Helpers
// ===========================================================================

// captureExporter is a test sdklog.Exporter that retains exported records for assertions.
type captureExporter struct {
	mu   sync.Mutex
	recs []sdklog.Record
}

func (c *captureExporter) Export(_ context.Context, records []sdklog.Record) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, r := range records {
		c.recs = append(c.recs, r.Clone()) // retain a snapshot; SDK may reuse record memory
	}
	return nil
}

func (c *captureExporter) Shutdown(context.Context) error { return nil }

func (c *captureExporter) ForceFlush(context.Context) error { return nil }

// snapshot returns a copy of captured records (safe to read without holding exporter lock during asserts).
func (c *captureExporter) snapshot() []sdklog.Record {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]sdklog.Record, len(c.recs))
	copy(out, c.recs)
	return out
}

// reset clears captured records so a single shared LoggerProvider/exporter can be reused across subtests.
func (c *captureExporter) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recs = nil
}
