package telemetry

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth"
)

// ############################################################################
// OTLP Metrics Init
// ############################################################################

var metricHTTPExporter *otlpmetrichttp.Exporter

// Initialize metrics exporter and meter provider.
func initializeMetrics(ctx context.Context, res *resource.Resource, conf *config.OTLPConfig, serviceName string) (err error) {
	// Configure metrics exporter to use TLS or not
	var httpSecurityOption otlpmetrichttp.Option
	switch conf.MetricsEndpoint().Scheme {
	case "http":
		log.Warn().Str("metrics_endpoint", conf.MetricsEndpoint().String()).Msg("enabling open telemetry metrics exporter with insecure http transport")
		httpSecurityOption = otlpmetrichttp.WithInsecure()
	case "https":
		var (
			transport *http.Transport
			ok        bool
		)
		if transport, ok = http.DefaultTransport.(*http.Transport); !ok {
			return errors.New("failed to create metrics exporter: no default tls client config found")
		}
		httpSecurityOption = otlpmetrichttp.WithTLSClientConfig(transport.TLSClientConfig)
	}

	// Initialize metrics exporter
	if metricHTTPExporter, err = otlpmetrichttp.New(
		ctx,
		otlpmetrichttp.WithEndpoint(conf.MetricsEndpoint().Host),
		otlpmetrichttp.WithURLPath(conf.MetricsEndpoint().Path),
		otlpmetrichttp.WithTemporalitySelector(temporalitySelector),
		httpSecurityOption,
		// NOTE: Basic auth is specific to OpenObserve. If we change to another
		// provider to send OTLP metrics then this may change to a different
		// auth format/mode/type.
		otlpmetrichttp.WithHeaders(map[string]string{
			"Authorization": fmt.Sprintf("Basic %s", conf.BasicAuth),
		}),
	); err != nil {
		return fmt.Errorf("failed to create metrics exporter: %w", err)
	}

	// Initialize meter provider
	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricHTTPExporter,
			sdkmetric.WithInterval(conf.SendInterval),
		)),
	)
	otel.SetMeterProvider(meterProvider)

	// Initialize all of the individual metrics themselves
	if err = initializeIndividualMetrics(serviceName); err != nil {
		return fmt.Errorf("failed to initialize one or more individual metric: %w", err)
	}

	return nil
}

// Shuts down the metrics exporter while flushing any metrics in the queue. This
// function is a no-op if metrics was never initialized.
func shutdownMetrics(ctx context.Context) error {
	// Shutdown the metrics HTTP exporter if it was initialized
	if metricHTTPExporter != nil {
		if err := metricHTTPExporter.Shutdown(ctx); err != nil {
			return fmt.Errorf("failed to shutdown metrics exporter: %w", err)
		}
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
	// FIXME: user session tracking
)

// Initializes each of the individual OTLP metrics.
func initializeIndividualMetrics(serviceName string) (err error) {
	var jerr error

	// Get the meter
	meter := otel.Meter(serviceName)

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

	// FIXME: user session tracking

	return err
}

// Returns user id and type attributes.
func UserAttributes(c *gin.Context) []attribute.KeyValue {
	attributes := []attribute.KeyValue{}

	// Add subject ID and type
	if claims, err := auth.GetClaims(c); err == nil {
		if subject, subjectID, err := claims.SubjectID(); err == nil {
			attributes = append(attributes, semconv.UserID(subjectID.String()))
			// NOTE: 'user.type' is a non-standard key (not in semconv)
			attributes = append(attributes, attribute.String("user.type", subject.String()))
		}
	}

	return attributes
}
