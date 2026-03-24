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
// If application logging was already installed, the root logger is rebuilt with the new hook.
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

	if appLoggingReady.Load() {
		installAppLogging()
	}
}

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
func LoggerFromDefault(args ...any) *rlog.Logger {
	l := rlog.New(rlog.Default().With(args...))
	applyFatalHookTo(l)
	return l
}

// setRlogDefault applies the fatal hook, then rlog.SetDefault and slog.SetDefault.
func setRlogDefault(l *rlog.Logger) {
	applyFatalHookTo(l)
	rlog.SetDefault(l)
	slog.SetDefault(l.Logger)
}

// installAppLogging configures the process root logger: stdout (JSON or text) with rlog
// level names, optionally fan-out to OpenTelemetry logs via otelslog when telemetry is on.
func installAppLogging() {
	conf := config.Get()
	opts := rlog.MergeWithCustomLevels(rlog.WithGlobalLevel(nil))
	var stdout slog.Handler
	if conf.ConsoleLog {
		stdout = slog.NewTextHandler(os.Stdout, opts)
	} else {
		stdout = slog.NewJSONHandler(os.Stdout, opts)
	}

	var root slog.Handler = stdout
	if !disabled && evLoggerProvider != nil {
		otelHandler := otelslog.NewHandler(ServiceName())
		root = &fanOutHandler{primary: stdout, secondary: otelHandler}
	}

	l := rlog.New(slog.New(root))
	setRlogDefault(l)
	appLoggingReady.Store(true)
}
