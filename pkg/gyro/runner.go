package gyro

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// The key for [Task.Metadata] used by the runner to determine [executionKind].
const executionKindMetadataKey = "endeavor.execution_kind"

// Identifies the kind of execution that is being performed in the Endeavor
// [horizon.Runner] implementation.
type executionKind uint8

const (
	// Unknown execution kind; will result in an error from the runner.
	executionKindUnresolved executionKind = iota

	// An Experiment execution is able to setup state on the Runner before
	// passing it to the [Gyro.horizon].
	executionKindExperiment

	// A Release execution runs from a [horizon.Handler] with a
	// [horizon.RunnerFactory], so it cannot setup state on the Runner initially
	// and this kind allows the generic Runner implementation to work.
	executionKindRelease

	// A non-release execution, such as Compass tasks, must not persist
	// generated state, only usage stats for the provider, integration tools, etc.
	executionKindUsageOnly
)

// runnerFactory creates a fresh runner for each Horizon handler request.
type runnerFactory struct {
	gyro *Gyro
}

var _ horizon.RunnerFactory = (*runnerFactory)(nil)

// NewRunner creates an unresolved runner.
func (f *runnerFactory) NewRunner(context.Context) (task.Runner, error) {
	return &Runner{gyro: f.gyro, kind: executionKindUnresolved}, nil
}

// Runner owns the execution-local state and finalization policy for one Horizon run.
type Runner struct {
	gyro         *Gyro
	kind         executionKind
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

// resolveExecutionKind reads and validates the trusted execution policy annotation.
func resolveExecutionKind(tsk *task.Task) (executionKind, error) {
	// TODO(MCP): resolve registered task metadata in Stage 2.
	return executionKindUnresolved, errors.ErrNotImplemented
}

// resolveExecutionPolicy sets the runner's execution kind before preparation.
func (r *Runner) resolveExecutionPolicy(tsk *task.Task) error {
	// TODO(MCP): validate metadata against explicitly attributed runners in Stage 2.
	return errors.ErrNotImplemented
}

// prepareExperiment establishes experiment attribution and selected tools.
func (r *Runner) prepareExperiment(ctx context.Context, tsk *task.Task) error {
	// TODO(MCP): resolve experiment state and bind its selected tools in Stage 2.
	return errors.ErrNotImplemented
}

// prepareRelease resolves the persisted release and its independent tool selection.
func (r *Runner) prepareRelease(ctx context.Context, tsk *task.Task) error {
	// TODO(MCP): resolve release attribution and bind its selected tools in Stage 2.
	return errors.ErrNotImplemented
}

// newExperimentRunner constructs a runner with trusted experiment attribution.
func newExperimentRunner(g *Gyro, generation *models.Generation, providerID, modelID ulid.ULID) *Runner {
	return &Runner{
		gyro:       g,
		kind:       executionKindExperiment,
		generation: generation,
		providerID: providerID,
		modelID:    modelID,
	}
}

// newUsageOnlyRunner constructs an explicitly attributed runner that owns no generation.
func newUsageOnlyRunner(g *Gyro) *Runner {
	return &Runner{gyro: g, kind: executionKindUsageOnly}
}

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

	// TODO(HorizonHandler): Resolve immutable deployment metadata by task ID and
	// initialize fresh release generation/model attribution here, before provider
	// preparation can fail. Experiment metadata stays with ExecuteExperiment.
	if r.generation != nil {
		if err = r.generation.Model.MarshalFrom(t.Model); err != nil {
			return err
		}
		if t.Input != nil {
			r.generation.InputModality = modality.NullModality{Modality: t.Input.Modality, Valid: !t.Input.Modality.IsZero()}
		}
		r.generation.OutputModality = modality.NullModality{Modality: t.Output.Modality, Valid: !t.Output.Modality.IsZero()}
	}

	// TODO(MCP): Bind authorized selections and implement CapabilityRunner; until
	// then reject tool-enabled tasks instead of silently dropping tools.
	if len(t.Capabilities) > 0 {
		return errors.New("Gyro tool calling is not supported yet")
	}

	if t.Provider == nil || t.Provider.IsZero() {
		// Lookup the default provider from the database.
		if t.Provider, err = r.gyro.RetrieveDefaultProviderConfig(ctx); err != nil {
			return err
		}
	} else {
		// Resolve the provider configuration from the database.
		if err = r.gyro.ResolveProvider(ctx, t.Provider); err != nil {
			return err
		}
	}

	if err = t.Provider.Validate(); err != nil {
		return fmt.Errorf("invalid provider %s: %w", t.Provider.ID, err)
	}
	r.providerID = t.Provider.ID
	return nil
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

// A finalizationError means retrying the entire execution could repeat completed
// inference. Workers stop automatic retries and leave the error for reconciliation.
type finalizationError struct{ error }

func (e *finalizationError) Unwrap() error { return e.error }

// Finalize persists only runner-owned release generations. Experiments are saved
// by ExecuteExperiment after Run returns, so their factory-created runners do nothing.
func (r *Runner) Finalize(ctx context.Context, result *task.Output, execErr error) error {
	if r.generation == nil {
		return nil
	}
	// TODO(HorizonHandler): Decide how accounting failures are repaired without
	// encouraging HTTP clients to repeat otherwise successful inference.
	_, err := r.gyro.persistGeneration(ctx, r.generation, result, execErr, r.providerID, r.modelID)

	// Horizon already returns execErr. This hook must report only persistence or
	// accounting failures, rather than returning the execution failure twice.
	var persistErr *finalizationError
	if errors.As(err, &persistErr) {
		return persistErr
	}
	return nil
}

// finalizeRun persists the generation and applicable usage for a completed run.
func (r *Runner) finalizeRun(ctx context.Context, output *task.Output, execErr error) error {
	// TODO(MCP): centralize bounded persistence and usage finalization in Stage 2.
	return errors.ErrNotImplemented
}

// recordMCPUsage flushes this run's integration deltas through the usage port.
func (r *Runner) recordMCPUsage(ctx context.Context) error {
	// TODO(MCP): persist the execution-local usage snapshot in Stage 2.
	return errors.ErrNotImplemented
}

// persistedGeneration returns only the generation whose write committed.
func (r *Runner) persistedGeneration() *models.Generation {
	// TODO(MCP): expose committed runner state after finalization is implemented.
	return nil
}
