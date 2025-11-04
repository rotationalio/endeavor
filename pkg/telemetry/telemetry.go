package telemetry

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.rtnl.ai/endeavor/pkg"
)

// Initializes telemetry functionality using OpenTelemetry protocol (OTLP).
func Initialize() (err error) { //FIXME: pass in a config
	var (
		ctx context.Context
		res *resource.Resource
	)

	// Create telemetry background context
	ctx = context.Background()

	// Create service resource
	if res, err = resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName("endeavor"),
			semconv.ServiceVersion(pkg.Version(false)),
			//FIXME: add environment, host, container, etc.?
		),
	); err != nil {
		return fmt.Errorf("failed to create resource: %w", err)
	}

	// Initialize metrics
	if err = initializeMetrics(ctx, res); err != nil {
		return err
	}

	return nil
}

// Shuts down telemetry while ensuring telemetry in the queue is flushed.
func Shutdown(ctx context.Context) (err error) {
	// Shutdown metrics
	if merr := shutdownMetrics(ctx); merr != nil {
		err = errors.Join(err, merr)
	}

	return err
}
