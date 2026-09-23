package telemetry

import (
	"context"
	"log/slog"
	"os"

	"go.opentelemetry.io/contrib/bridges/otelslog"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/rlog/console"
)

// installAppLogging configures the process root logger: stdout (JSON or text) with rlog
// level names, optionally fan-out to OpenTelemetry logs via otelslog when telemetry is on.
func installAppLogging() {
	// Get the configured log level, set it as the global log level, and merge
	// custom level string replacer.
	conf := config.MustGet()
	rlog.SetLevel(conf.GetLogLevel())
	opts := &console.Options{
		HandlerOptions: rlog.MergeWithCustomLevels(rlog.WithGlobalLevel(nil)),
	}

	// Create the stdout handler: text or JSON.
	var stdout slog.Handler
	if conf.ConsoleLog {
		stdout = tracing.WrapHandlerWithSpanContext(console.New(os.Stdout, opts))
	} else {
		stdout = tracing.WrapHandlerWithSpanContext(slog.NewJSONHandler(os.Stdout, opts.HandlerOptions))
	}

	// If telemetry is enabled, fan-out to OpenTelemetry logs via otelslog.
	var root slog.Handler = stdout
	if !disabled && evLoggerProvider != nil {
		// MultiHandler enables a record when any child handler is enabled. The
		// OTEL handler has no configured level, so we use a levelHandler wrapper
		// to filter log records based on the configured rlog level.
		otelHandler := &levelHandler{
			wrapped: otelslog.NewHandler(ServiceName()),
			level:   rlog.Level,
		}
		root = slog.NewMultiHandler(stdout, otelHandler)
	}

	// Create the root logger and set it as the default rlog logger.
	rlog.SetDefault(rlog.New(slog.New(root)))
}

// Applies a level threshold before delegating to a wrapped handler. Useful
// for handlers that do not expose easy knobs for minimum level, such as for
// [otelslog.NewHandler] handlers.
type levelHandler struct {
	wrapped slog.Handler
	level   func() slog.Level
}

func (h *levelHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= h.level() && h.wrapped.Enabled(ctx, level)
}

func (h *levelHandler) Handle(ctx context.Context, record slog.Record) error {
	return h.wrapped.Handle(ctx, record)
}

func (h *levelHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &levelHandler{wrapped: h.wrapped.WithAttrs(attrs), level: h.level}
}

func (h *levelHandler) WithGroup(name string) slog.Handler {
	return &levelHandler{wrapped: h.wrapped.WithGroup(name), level: h.level}
}
