package telemetry

import (
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/gimlet/auth"
)

// ############################################################################
// Individual OTLP Metrics
// ############################################################################

var (
	AgentsCreatedCounter metric.Int64Counter
	TasksCreatedCounter  metric.Int64Counter
	RunsCreatedCounter   metric.Int64Counter
	UserSessionCounter   metric.Int64Counter
)

// Initializes each of the individual OTLP metrics.
func initializeIndividualMetrics(serviceName string) (err error) {
	var jerr error

	// Get the meter
	meter := otel.Meter(serviceName, metric.WithInstrumentationVersion(pkg.Version(false)))

	// AgentsCreatedCounter
	if AgentsCreatedCounter, jerr = meter.Int64Counter("agents.created.count",
		metric.WithDescription("The number of Agents created."),
		metric.WithUnit("count"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the agents created counter: %w", jerr))
	}

	// TasksCreatedCounter
	if TasksCreatedCounter, jerr = meter.Int64Counter("tasks.created.count",
		metric.WithDescription("The number of Tasks created."),
		metric.WithUnit("count"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the tasks created counter: %w", jerr))
	}

	// RunsCreatedCounter
	if RunsCreatedCounter, jerr = meter.Int64Counter("runs.created.count",
		metric.WithDescription("The number of Runs created."),
		metric.WithUnit("count"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the runs created counter: %w", jerr))
	}

	// UserSessionCounter
	// NOTE: the user session duration is to be determined by taking the first
	// and last counter events emitted and take their time difference; the
	// [SessionTelemetryTracking] middleware will increment this counter when
	// the user makes a request after a specific time interval has passed.
	if UserSessionCounter, jerr = meter.Int64Counter("users.session.active",
		metric.WithDescription("A monotonically increasing counter emitted on a periodic basis to track a user's session duration."),
		metric.WithUnit("count"),
	); jerr != nil {
		err = errors.Join(err, fmt.Errorf("failed to initialize the user session counter: %w", jerr))
	}

	return err
}

// Returns user id and type attributes from the context's auth claims.
func UserAttributes(c *gin.Context) []attribute.KeyValue {
	// Default attributes
	// NOTE: 'user.type' is a non-standard key (not in current semconv)
	idAttr := semconv.UserID("unknown")
	typeAttr := attribute.String("user.type", "unknown")

	// Add subject ID and type
	if claims, err := auth.GetClaims(c); err == nil {
		if subject, subjectID, err := claims.SubjectID(); err == nil {
			idAttr = semconv.UserID(subjectID.String())
			// NOTE: 'user.type' is a non-standard key (not in current semconv)
			typeAttr = attribute.String("user.type", subject.String())
		}
	}

	return []attribute.KeyValue{idAttr, typeAttr}
}
