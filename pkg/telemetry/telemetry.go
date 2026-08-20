package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/o11y"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
)

const (
	DefaultServiceName = pkg.Name
)

type shutdownFn struct {
	name string
	fn   func(context.Context) error
}

var (
	disabled bool
	shutdown []shutdownFn
	initmu   sync.Once
	initerr  error
	closemu  sync.Mutex
	closeerr error

	evResource       *resource.Resource
	evPropagator     propagation.TextMapPropagator
	evTracerProvider *trace.TracerProvider
	evMeterProvider  *metric.MeterProvider
	evLoggerProvider *log.LoggerProvider
)

// Middleware returns the gimlet o11y middleware configured using the setup function.
func Middleware() (middleware gin.HandlerFunc, err error) {
	// NOTE: setup is thread safe and can be called multiple times.
	if err = Setup(context.Background()); err != nil {
		return nil, err
	}

	// If telemetry is disabled then do not activate the o11y middleware.
	// NOTE: the setupRoutes() method must filter nil handlers.
	if disabled {
		return nil, nil
	}

	opts := []o11y.Option{
		o11y.WithFilter(o11y.FilterStatus),
		o11y.WithPropagators(evPropagator),
		o11y.WithTracerProvider(evTracerProvider),
		o11y.WithMeterProvider(evMeterProvider),
	}

	// Return the gimlet o11y middleware configured using the setup function.
	return o11y.Middleware(ServiceAddr(), opts...), nil
}

// Setup initializes the opentelemetry sdk components and sets them as the global
// providers. In general, the setup is primarily configured via the standard OTEL_*
// environment variables, and to a limited extent via the config package.
//
// The setup function is idempotent and can be called multiple times, but will only be
// configured once; modifying the environment after the first call will have no effect.
func Setup(ctx context.Context) (err error) {
	initmu.Do(func() { setup(ctx) })
	return initerr
}

func setup(ctx context.Context) {
	closemu.Lock()
	defer closemu.Unlock()

	// Setup module telemetry handlers
	shutdown = make([]shutdownFn, 0, 4)
	initerr = nil
	closeerr = nil

	// If telemetry is disabled then setup no-op handlers for opentelemetry sdk
	// components. NOTE: this will override any OTEL_* environment variables.
	conf := config.MustGet()
	if !conf.Telemetry.Enabled {
		disableTelemetry(ctx)
		return
	}

	// Cleanup is only called if there is an error during setup; shutting down any
	// open telemetry sdk objects that have been created before the error occurred.
	cleanup := func(ctx context.Context) error {
		for _, fn := range shutdown {
			if err := fn.fn(ctx); err != nil {
				closeerr = errors.Join(closeerr, fmt.Errorf("%s shutdown: %w", fn.name, err))
			}
		}

		shutdown = nil
		return closeerr
	}

	var err error
	if evResource, err = newResource(ctx); err != nil {
		initerr = errors.Join(err, cleanup(ctx))
		return
	}

	// Set up propagator
	if evPropagator, err = newPropagator(); err != nil {
		initerr = errors.Join(err, cleanup(ctx))
		return
	}
	otel.SetTextMapPropagator(evPropagator)

	// Set up tracer provider
	if evTracerProvider, err = newTracerProvider(ctx, evResource); err != nil {
		initerr = errors.Join(err, cleanup(ctx))
		return
	}
	shutdown = append(shutdown, shutdownFn{name: "trace provider", fn: evTracerProvider.Shutdown})
	otel.SetTracerProvider(evTracerProvider)

	// Set up meter provider
	if evMeterProvider, err = newMeterProvider(ctx, evResource); err != nil {
		initerr = errors.Join(err, cleanup(ctx))
		return
	}
	shutdown = append(shutdown, shutdownFn{name: "meter provider", fn: evMeterProvider.Shutdown})
	otel.SetMeterProvider(evMeterProvider)

	// Initialize all custom metrics
	if err = initializeIndividualMetrics(ServiceName()); err != nil {
		initerr = errors.Join(err, cleanup(ctx))
		return
	}

	// Set up logger provider
	if evLoggerProvider, err = newLoggerProvider(ctx, evResource); err != nil {
		initerr = errors.Join(err, cleanup(ctx))
		return
	}
	shutdown = append(shutdown, shutdownFn{name: "logger provider", fn: evLoggerProvider.Shutdown})
	global.SetLoggerProvider(evLoggerProvider)

	installAppLogging()
}

func Shutdown(ctx context.Context) error {
	closemu.Lock()
	if shutdown == nil {
		closemu.Unlock()
		return closeerr
	}

	for _, fn := range shutdown {
		if err := fn.fn(ctx); err != nil {
			closeerr = errors.Join(closeerr, fmt.Errorf("%s shutdown: %w", fn.name, err))
		}
	}

	shutdown = nil
	closemu.Unlock()

	return closeerr
}

func Disabled() bool {
	return disabled
}

func Propagator() propagation.TextMapPropagator {
	return evPropagator
}

func TracerProvider() *trace.TracerProvider {
	return evTracerProvider
}

func MeterProvider() *metric.MeterProvider {
	return evMeterProvider
}

func LoggerProvider() *log.LoggerProvider {
	return evLoggerProvider
}

// Returns the service name for use in the otel resource. By default it is "endeavor"
// but can be overridden by the `$OTEL_SERVICE_NAME` environment variable. This method
// is used to ensure the service name is consistent across all components including
// logging (which might use a separate resource).
func ServiceName() string {
	// Use Get, not MustGet: operator CLIs open Postgres before coffer keys are configured.
	conf, err := config.Get()
	if err != nil || conf.Telemetry.ServiceName == "" {
		return DefaultServiceName
	}
	return conf.Telemetry.ServiceName
}

// Returns the service address for use in otel http server tracing. This address
// can be set by the `$GIMLET_OTEL_SERVICE_ADDR` environment variable. If not set by
// this value then it is inferred from the bind address and the name of the pod or the
// hostname of the machine running the service.
//
// The service address must be the primary server name if it is known. E.g. the server
// name directive in an Apache or Nginx configuration. More generically, the primary
// server name would be the host header value that matches the default virtual host of
// an HTTP server. It should include the host identifier and if a port is used to route
// to the server that port identifier should be included as an appropriate port suffix.
// If this name is not known, server should be an empty string.
func ServiceAddr() string {
	// If the service address is set in the configuration then return it.
	conf := config.MustGet()
	if conf.Telemetry.ServiceAddr != "" {
		return conf.Telemetry.ServiceAddr
	}

	// Attempt to infer the service address from the bind address.
	var (
		host string
		port string
		err  error
	)

	if host, port, err = net.SplitHostPort(conf.BindAddr); err != nil {
		return ""
	}

	// If the host is specified in the bind address then return it (normalizing localhost)
	if host != "" {
		if host == "127.0.0.1" {
			return fmt.Sprintf("localhost:%s", port)
		}
		return conf.BindAddr
	}

	// Attempt to get the pod name from the environment.
	if pod, ok := os.LookupEnv("POD_NAME"); ok && pod != "" {
		return fmt.Sprintf("%s:%s", pod, port)
	}

	// Attempt to get the hostname from the environment.
	if hostname, err := os.Hostname(); err == nil && hostname != "" {
		return fmt.Sprintf("%s:%s", hostname, port)
	}

	return ""
}
