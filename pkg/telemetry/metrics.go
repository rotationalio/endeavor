package telemetry

import (
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
)

// ############################################################################
// Individual OTLP Metrics
// ############################################################################

var (
	AgentsCounter        metric.Int64UpDownCounter
	TasksCounter         metric.Int64UpDownCounter
	TasksVersionsCounter metric.Int64UpDownCounter
	ExperimentsCounter   metric.Int64UpDownCounter
)

// Increase the system agents count by 1.
func IncrAgentsCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if AgentsCounter != nil {
		AgentsCounter.Add(ctx, 1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Decrease the system agents count by 1.
func DecrAgentsCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if AgentsCounter != nil {
		AgentsCounter.Add(ctx, -1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Increase the system tasks count by 1.
func IncrTasksCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if TasksCounter != nil {
		TasksCounter.Add(ctx, 1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Decrease the system tasks count by 1.
func DecrTasksCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if TasksCounter != nil {
		TasksCounter.Add(ctx, -1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Increase the system task versions count by 1.
func IncrTasksVersionsCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if TasksVersionsCounter != nil {
		TasksVersionsCounter.Add(ctx, 1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Decrease the system task versions count by 1.
func DecrTasksVersionsCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if TasksVersionsCounter != nil {
		TasksVersionsCounter.Add(ctx, -1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Increase the system experiments count by 1.
func IncrExperimentsCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if ExperimentsCounter != nil {
		ExperimentsCounter.Add(ctx, 1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Decrease the system experiments count by 1.
func DecrExperimentsCounter(ctx context.Context, attrs ...attribute.KeyValue) {
	if ExperimentsCounter != nil {
		ExperimentsCounter.Add(ctx, -1, metric.WithAttributeSet(attribute.NewSet(attrs...)))
	}
}

// Initializes each of the individual OTLP metrics.
func initializeIndividualMetrics(serviceName string) (err error) {
	var jerr error

	// Get the meter
	meter := otel.Meter(serviceName, metric.WithInstrumentationVersion(pkg.Version(false)))

	if AgentsCounter, jerr = meter.Int64UpDownCounter(attrs.Namespace+"agents.count",
		metric.WithDescription("The number of Agents currently active in all Endeavor services."),
		metric.WithUnit("agents"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the agents counter: %w", jerr))
	}

	if TasksCounter, jerr = meter.Int64UpDownCounter(attrs.Namespace+"tasks.count",
		metric.WithDescription("The number of Tasks currently active in all Endeavor services."),
		metric.WithUnit("tasks"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the tasks counter: %w", jerr))
	}

	if TasksVersionsCounter, jerr = meter.Int64UpDownCounter(attrs.Namespace+"task_versions.count",
		metric.WithDescription("The number of deployed Tasks versions currently active in all Endeavor services."),
		metric.WithUnit("task_versions"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the task versions counter: %w", jerr))
	}

	if ExperimentsCounter, jerr = meter.Int64UpDownCounter(attrs.Namespace+"experiments.count",
		metric.WithDescription("The number of Experiments currently active in all Endeavor services."),
		metric.WithUnit("experiments"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the experiments counter: %w", jerr))
	}

	return err
}
