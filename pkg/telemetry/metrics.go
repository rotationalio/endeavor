package telemetry

import (
	"errors"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// ############################################################################
// Individual OTLP Metrics
// ############################################################################

var (
	AgentsCreatedCounter metric.Int64Counter
	TasksCreatedCounter  metric.Int64Counter
	RunsCreatedCounter   metric.Int64Counter
)

// Initializes each of the individual OTLP metrics.
func initializeIndividualMetrics(serviceName string) (err error) {
	var jerr error

	// Get the meter
	meter := otel.Meter(serviceName, metric.WithInstrumentationVersion(pkg.Version(false)))

	// AgentsCreatedCounter
	if AgentsCreatedCounter, jerr = meter.Int64Counter(teltrace.EndeavorAttributeNamespace+"agents.created.count",
		metric.WithDescription("The number of Agents created."),
		metric.WithUnit("count"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the agents created counter: %w", jerr))
	}

	// TasksCreatedCounter
	if TasksCreatedCounter, jerr = meter.Int64Counter(teltrace.EndeavorAttributeNamespace+"tasks.created.count",
		metric.WithDescription("The number of Tasks created."),
		metric.WithUnit("count"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the tasks created counter: %w", jerr))
	}

	// RunsCreatedCounter
	if RunsCreatedCounter, jerr = meter.Int64Counter(teltrace.EndeavorAttributeNamespace+"runs.created.count",
		metric.WithDescription("The number of Runs created."),
		metric.WithUnit("count"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the runs created counter: %w", jerr))
	}

	return err
}
