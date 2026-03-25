package telemetry

import (
	"log/slog"
	"os"
	"sync/atomic"

	otelslog "go.opentelemetry.io/contrib/bridges/otelslog"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/x/rlog"
)

// fatalShutdown holds the optional hook rlog.Fatal invokes before os.Exit (e.g. graceful
// server shutdown). Registered from the server before telemetry installs the root logger.
var fatalShutdown atomic.Pointer[func()]

// appLoggingReady is set after installAppLogging runs so RegisterFatalShutdown can rebuild
// the root logger when the hook is registered late.
var appLoggingReady atomic.Bool

// RegisterFatalShutdown sets the function called after rlog.Fatal / FatalAttrs logs.
func RegisterFatalShutdown(fn func()) {
	if fn == nil {
		fatalShutdown.Store(nil)
	} else {
		// Copy fn to the heap: &fn would be the stack address of the parameter and would
		// not be valid after this function returns.
		p := new(func())
		*p = fn
		fatalShutdown.Store(p)
	}

	// If application logging was already installed, the root logger is rebuilt
	// with the new hook.
	if appLoggingReady.Load() {
		installAppLogging()
	}
}

// applyFatalHookTo applies the fatal shutdown hook to the logger.
// TODO: later when we update rlog to do this itself we can remove this function.
func applyFatalHookTo(l *rlog.Logger) {
	if fnPtr := fatalShutdown.Load(); fnPtr != nil {
		l.SetExitFunc(*fnPtr)
	}
}

// LoggerFromDefault returns a new *rlog.Logger with attributes merged from the default
// logger and reapplies the fatal shutdown hook from RegisterFatalShutdown when set.
//
// Prefer this over rlog.New(rlog.Default().With(...)), which drops SetExitFunc on the
// wrapper until rlog adds With methods on *rlog.Logger that preserve it.
// TODO: later when we update rlog to do this itself we can remove this function.
func LoggerFromDefault(args ...any) *rlog.Logger {
	l := rlog.New(rlog.Default().With(args...))
	applyFatalHookTo(l)
	return l
}

// setRlogDefault applies the fatal hook, then rlog.SetDefault and slog.SetDefault.
// TODO: later when we update rlog to do this itself we can remove this function.
func setRlogDefault(l *rlog.Logger) {
	applyFatalHookTo(l)
	rlog.SetDefault(l)
	slog.SetDefault(l.Logger)
}

// installAppLogging configures the process root logger: stdout (JSON or text) with rlog
// level names, optionally fan-out to OpenTelemetry logs via otelslog when telemetry is on.
func installAppLogging() {
	// Get the configuration and merge with custom levels.
	conf := config.Get()
	opts := rlog.MergeWithCustomLevels(rlog.WithGlobalLevel(nil))

	// Create the stdout handler: text or JSON.
	var stdout slog.Handler
	if conf.ConsoleLog {
		stdout = slog.NewTextHandler(os.Stdout, opts)
	} else {
		stdout = slog.NewJSONHandler(os.Stdout, opts)
	}

	// If telemetry is enabled, fan-out to OpenTelemetry logs via otelslog.
	var root slog.Handler = stdout
	if !disabled && evLoggerProvider != nil {
		otelHandler := otelslog.NewHandler(ServiceName())
		root = &fanOutHandler{primary: stdout, secondary: otelHandler}
	}

	// Create the root logger and set it as the default rlog logger.
	// NOTE: this will also apply the fatal shutdown hook.
	l := rlog.New(slog.New(root))
	setRlogDefault(l)

	// Set the appLoggingReady flag to true so RegisterFatalShutdown will
	// rebuild the root logger when the hook is registered late.
	appLoggingReady.Store(true)
}
