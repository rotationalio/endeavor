package telemetry

import (
	"context"
	"errors"
	"fmt"

	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/config"
)

// Initializes telemetry functionality using OpenTelemetry protocol (OTLP).
func Initialize(conf *config.OTLPConfig, serviceName, orgID string) (err error) {
	var (
		ctx context.Context
		res *resource.Resource
	)

	// Skip initialization if telemetry is not enabled
	if !conf.Enabled() {
		log.Info().Msg("skipping server telemetry init because is is not enabled")
		return nil
	}

	// Create telemetry background context
	ctx = context.Background()

	// Create service resource
	if res, err = resource.New(ctx,
		// Detectors ([resource.Detector])
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithProcess(),
		resource.WithOS(),
		resource.WithContainer(),
		resource.WithHost(),
		// Custom attributes
		// NOTE: these custom attributes should go last so they override any
		// attributes set by the resource detectors above
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(pkg.Version(false)),
			semconv.ServiceInstanceID(orgID),
		),
	); err != nil {
		return fmt.Errorf("failed to create resource: %w", err)
	}

	// Initialize metrics
	if err = initializeMetrics(ctx, res, conf, serviceName); err != nil {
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
