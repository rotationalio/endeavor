package telemetry

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
)

var metricExporter *otlpmetrichttp.Exporter

// Initialize metrics exporter and meter provider.
func initializeMetrics(ctx context.Context, res *resource.Resource) (err error) { //FIXME: take config
	// Configure metrics exporter
	if metricExporter, err = otlpmetrichttp.New(
		ctx,
		otlpmetrichttp.WithEndpoint("localhost:5080"), //FIXME: use endpoint from config
		otlpmetrichttp.WithURLPath("/api/default/v1/metrics"),
		otlpmetrichttp.WithHeaders(map[string]string{
			"Authorization": "Basic TOKEN", //FIXME: use auth token from config
		}),
	); err != nil {
		return fmt.Errorf("could not configure metrics exporter: %w", err)
	}

	// Configure meter provider
	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter,
			sdkmetric.WithInterval(1*time.Second),
		)),
	)
	otel.SetMeterProvider(meterProvider)

	return nil
}

// Shuts down the metrics exporter while flushing any metrics in the queue.
func shutdownMetrics(ctx context.Context) error {
	if err := metricExporter.Shutdown(ctx); err != nil {
		return fmt.Errorf("could not shutdown metrics exporter: %w", err)
	}

	return nil
}
