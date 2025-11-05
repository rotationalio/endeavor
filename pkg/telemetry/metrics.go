package telemetry

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.rtnl.ai/endeavor/pkg/config"
)

// ############################################################################
// OTLP Metrics Init
// ############################################################################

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

	// Initialize all of the individual metrics themselves
	if err = initializeIndividualMetrics(); err != nil {
		return fmt.Errorf("failed to initialize one or more individual metric: %w", err)
	}

	return nil
}

// Shuts down the metrics exporter while flushing any metrics in the queue.
func shutdownMetrics(ctx context.Context) error {
	if err := metricExporter.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown metrics exporter: %w", err)
	}

	return nil
}

// Returns [metricdata.DeltaTemporality] for monotonic counters and histograms
// and returns [metricdata.CumulativeTemporality] for all others.
func temporalitySelector(kind sdkmetric.InstrumentKind) metricdata.Temporality {
	switch kind {
	// Delta
	case sdkmetric.InstrumentKindCounter,
		sdkmetric.InstrumentKindObservableCounter,
		sdkmetric.InstrumentKindHistogram:
		return metricdata.DeltaTemporality
	default:
		// [sdkmetric.InstrumentKindGauge]
		// [sdkmetric.InstrumentKindObservableGauge]
		// [sdkmetric.InstrumentKindUpDownCounter]
		// [sdkmetric.InstrumentKindObservableUpDownCounter]
		return metricdata.CumulativeTemporality
	}
}

// ############################################################################
// Individual OTLP Metrics
// ############################################################################

var (
	AgentsCreatedCounter metric.Int64Counter
	TasksCreatedCounter  metric.Int64Counter
	RunsCreatedCounter   metric.Int64Counter
)

// Initializes each of the individual OTLP metrics.
func initializeIndividualMetrics() (err error) {
	var jerr error

	// Get the meter
	meter := otel.Meter(ServiceName)

	// AgentsCreatedCounter
	if AgentsCreatedCounter, jerr = meter.Int64Counter("agents_created",
		metric.WithDescription("The number of Agents created."),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the 'agents_created' counter: %w", jerr))
	}

	// TasksCreatedCounter
	if TasksCreatedCounter, jerr = meter.Int64Counter("tasks_created",
		metric.WithDescription("The number of Tasks created."),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the 'tasks_created' counter: %w", jerr))
	}

	// RunsCreatedCounter
	if RunsCreatedCounter, jerr = meter.Int64Counter("runs_created",
		metric.WithDescription("The number of Runs created."),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the 'runs_created' counter: %w", jerr))
	}

	return err
}
