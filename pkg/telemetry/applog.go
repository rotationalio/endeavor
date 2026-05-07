package telemetry

import (
	"log/slog"
	"os"

	otelslog "go.opentelemetry.io/contrib/bridges/otelslog"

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
		otelHandler := otelslog.NewHandler(ServiceName())
		root = slog.NewMultiHandler(stdout, otelHandler)
	}

	// Create the root logger and set it as the default rlog logger.
	rlog.SetDefault(rlog.New(slog.New(root)))
}
