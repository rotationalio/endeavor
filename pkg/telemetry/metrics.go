package telemetry

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/sdk/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.rtnl.ai/endeavor/pkg/config"
)

var metricExporter *otlpmetrichttp.Exporter

// Initialize metrics exporter and meter provider.
func initializeMetrics(ctx context.Context, res *resource.Resource, conf *config.OTLPConfig) (err error) {
	// Configure metrics exporter
	if metricExporter, err = otlpmetrichttp.New(
		ctx,
		otlpmetrichttp.WithEndpoint(fmt.Sprintf("%s:%d", conf.Hostname, conf.Port)),
		otlpmetrichttp.WithURLPath(conf.MetricsURLPath),
		otlpmetrichttp.WithHeaders(map[string]string{
			"Authorization": fmt.Sprintf("Basic %s", conf.BasicAuth),
		}),
		otlpmetrichttp.WithTemporalitySelector(temporalitySelector), // TODO: delta or cumulative?
		otlpmetrichttp.WithInsecure(),                               // TODO: can we use TLS?
	); err != nil {
		return fmt.Errorf("failed to create metrics exporter: %w", err)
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

// Returns [metricdata.DeltaTemporality] for monotonic counters and histograms
// and returns [metricdata.CumulativeTemporality] for all others.
func temporalitySelector(kind metric.InstrumentKind) metricdata.Temporality {
	switch kind {
	// Delta
	case metric.InstrumentKindCounter,
		metric.InstrumentKindObservableCounter,
		metric.InstrumentKindHistogram:
		return metricdata.DeltaTemporality
	default:
		// [metric.InstrumentKindGauge]
		// [metric.InstrumentKindObservableGauge]
		// [metric.InstrumentKindUpDownCounter]
		// [metric.InstrumentKindObservableUpDownCounter]
		return metricdata.CumulativeTemporality
	}
}
