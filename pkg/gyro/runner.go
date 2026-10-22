package gyro

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// A finalizationError means retrying the entire execution could repeat completed
// inference. Workers stop automatic retries and leave the error for reconciliation.
type finalizationError struct{ error }

// Unwrap returns the persistence or accounting failure.
func (e *finalizationError) Unwrap() error { return e.error }

// runnerFactory creates a fresh runner for each Horizon handler request.
type runnerFactory struct {
	gyro *Gyro
}

var _ horizon.RunnerFactory = (*runnerFactory)(nil)

// NewRunner creates an unresolved runner.
func (f *runnerFactory) NewRunner(context.Context) (task.Runner, error) {
	return &Runner{gyro: f.gyro, kind: execution.Unresolved}, nil
}

// newExperimentRunner constructs a runner with trusted experiment attribution.
func newExperimentRunner(g *Gyro, generation *models.Generation, modelID ulid.ULID) *Runner {
	return &Runner{
		gyro:       g,
		kind:       execution.Experiment,
		generation: generation,
		modelID:    modelID,
	}
}

// Runner owns the execution-local state and finalization policy for one Horizon run.
type Runner struct {
	gyro         *Gyro
	kind         execution.Kind
	providerID   ulid.ULID
	modelID      ulid.ULID
	generation   *models.Generation
	persisted    *models.Generation
	toolSet      mcp.ToolSet
	capabilities *capabilitySet
}

var (
	_ horizon.Runner           = (*Runner)(nil)
	_ horizon.ContextProcessor = (*Runner)(nil)
	_ horizon.CapabilityRunner = (*Runner)(nil)
)

// The prepare method will always be called first allowing the runner to get access
// to the task configuration and to perform any necessary setup. Task validation
// should occur at this step as in general, the runner should error as early as
// possible in the task flow.
//
// Gyro prepares the task by getting the provider and credentials from the database if
// not set on the task itself. Horizon owns inference-client construction and reuse.
func (r *Runner) Prepare(ctx context.Context, t *task.Task) (err error) {
	var attrOpt trace.SpanStartOption
	if t != nil {
		attrOpt = trace.WithAttributes(
			attrs.ULID(resource.Task, t.ID),
			attrs.Slug(resource.Task, t.Slug),
		)
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.prepare", attrOpt)
	defer func() { spanEnd("runner preparation completed", err) }()

	if err = r.resolveExecutionPolicy(t); err != nil {
		teltrace.AddSpanEvent(ctx, "gyro.runner.policy.invalid")
		return err
	}

	switch r.kind {
	case execution.Experiment:
		return r.prepareExperiment(ctx, t)
	case execution.Release:
		return r.prepareRelease(ctx, t)
	case execution.UsageOnly:
		t.Capabilities = nil
		return r.prepareProvider(ctx, t, ulid.Zero)
	default:
		return errors.New("runner execution kind is unresolved")
	}
}

// Store and preprocess the context before rendering the prompts.
func (r *Runner) ProcessContext(context prompts.Context) (_ prompts.Context, err error) {
	if r.generation != nil {
		err = r.generation.Context.MarshalFrom(context)
	}
	if err != nil {
		return nil, err
	}
	return context, nil
}
