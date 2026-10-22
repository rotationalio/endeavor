package gyro

import (
	"context"
	"fmt"
	"log/slog"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=======================================================================
// Runner types
//=======================================================================

// The key for [task.Task.Metadata] used by the runner to determine [executionKind].
const executionKindMetadataKey = models.ExecutionKindMetadataKey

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

// A finalizationError means retrying the entire execution could repeat completed
// inference. Workers stop automatic retries and leave the error for reconciliation.
type finalizationError struct{ error }

// Unwrap returns the persistence or accounting failure.
func (e *finalizationError) Unwrap() error { return e.error }

//=======================================================================
// Runner factory
//=======================================================================

// runnerFactory creates a fresh runner for each Horizon handler request.
type runnerFactory struct {
	gyro *Gyro
}

var _ horizon.RunnerFactory = (*runnerFactory)(nil)

// NewRunner creates an unresolved runner.
func (f *runnerFactory) NewRunner(context.Context) (task.Runner, error) {
	return &Runner{gyro: f.gyro, kind: executionKindUnresolved}, nil
}

//=======================================================================
// Runner constructors
//=======================================================================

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

//=======================================================================
// Runner
//=======================================================================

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
	case executionKindExperiment:
		return r.prepareExperiment(ctx, t)
	case executionKindRelease:
		return r.prepareRelease(ctx, t)
	case executionKindUsageOnly:
		t.Capabilities = nil
		return r.prepareProvider(ctx, t)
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

// Finalize saves generation and usage data for the execution.
func (r *Runner) Finalize(ctx context.Context, result *task.Output, execErr error) error {
	return r.finalizeRun(ctx, result, execErr)
}

// finalizeRun persists the generation and applicable usage for a completed run.
func (r *Runner) finalizeRun(ctx context.Context, output *task.Output, execErr error) (err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.finalize",
		trace.WithAttributes(attribute.Int("gyro.execution_kind", int(r.kind))),
	)
	defer func() { spanEnd("runner finalization completed", err) }()

	var finalizationErrors []error
	if r.generation != nil {
		persisted, persistErr := r.gyro.persistGeneration(ctx, r.generation, output, execErr, r.providerID, r.modelID)
		if persisted != nil && !persisted.ID.IsZero() {
			r.persisted = persisted
		}
		var finalErr *finalizationError
		if errors.As(persistErr, &finalErr) {
			finalizationErrors = append(finalizationErrors, finalErr)
		}
	} else if output != nil && r.kind == executionKindUsageOnly {
		usage := executionUsage(output, execErr)
		providerRef := ""
		if !r.providerID.IsZero() {
			providerRef = r.providerID.String()
		}
		if usageErr := r.gyro.db.RecordUsageDelta(ctx, &usage, providerRef, output.Model.Slug); usageErr != nil {
			rlog.ErrorAttrs(ctx, "Gyro usage-only accounting failed", slog.Any("error", usageErr))
			finalizationErrors = append(finalizationErrors, fmt.Errorf("record usage-only inference usage: %w", usageErr))
		}
	}

	if usageErr := r.recordMCPUsage(ctx); usageErr != nil {
		rlog.ErrorAttrs(ctx, "Gyro MCP usage accounting failed", slog.Any("error", usageErr))
		finalizationErrors = append(finalizationErrors, usageErr)
	}

	return errors.Join(finalizationErrors...)
}

// recordMCPUsage flushes this run's integration deltas through the usage port.
func (r *Runner) recordMCPUsage(ctx context.Context) error {
	if r.toolSet == nil {
		return nil
	}
	usage := r.toolSet.Usage()
	if len(usage) == 0 {
		return nil
	}
	if r.gyro.mcpTools.Usage == nil {
		return errors.New("MCP usage recorder is required for selected tools")
	}
	if err := r.gyro.mcpTools.Usage.RecordToolUsage(ctx, usage); err != nil {
		return fmt.Errorf("record MCP tool usage: %w", err)
	}
	return nil
}

// persistedGeneration returns only the generation whose write committed.
func (r *Runner) persistedGeneration() *models.Generation {
	return r.persisted
}

// prepareAttribution copies task model and modality data to the generation.
func (r *Runner) prepareAttribution(tsk *task.Task) error {
	if r.generation == nil {
		return errors.New("generation attribution is required")
	}
	if err := r.generation.Model.MarshalFrom(tsk.Model); err != nil {
		return fmt.Errorf("save generation model attribution: %w", err)
	}
	if tsk.Input != nil {
		r.generation.InputModality = modality.NullModality{
			Modality: tsk.Input.Modality,
			Valid:    !tsk.Input.Modality.IsZero(),
		}
	}
	if tsk.Output != nil {
		r.generation.OutputModality = modality.NullModality{
			Modality: tsk.Output.Modality,
			Valid:    !tsk.Output.Modality.IsZero(),
		}
	}
	return nil
}

// prepareProvider resolves and validates the provider on a task.
func (r *Runner) prepareProvider(ctx context.Context, tsk *task.Task) error {
	var err error
	if tsk.Provider == nil || tsk.Provider.IsZero() {
		tsk.Provider, err = r.gyro.RetrieveDefaultProviderConfig(ctx)
	} else {
		err = r.gyro.ResolveProvider(ctx, tsk.Provider)
	}
	if err != nil {
		return fmt.Errorf("prepare task provider: %w", err)
	}
	if err := tsk.Provider.Validate(); err != nil {
		return fmt.Errorf("invalid provider %s: %w", tsk.Provider.ID, err)
	}
	r.providerID = tsk.Provider.ID
	return nil
}

// bindTools loads selected tools and assigns their model-facing names.
func (r *Runner) bindTools(ctx context.Context, tsk *task.Task, ids []mcp.ToolID) error {
	if len(ids) == 0 {
		r.toolSet = nil
		r.capabilities = &capabilitySet{bindings: make(map[capabilities.Name]capabilityBinding)}
		tsk.Capabilities = nil
		return nil
	}
	if r.gyro.mcpTools.Tools == nil || r.gyro.mcpTools.Usage == nil {
		return errors.New("MCP tool execution dependencies are required for selected tools")
	}

	toolSet, err := r.gyro.mcpTools.Tools.LoadTools(ctx, ids)
	if err != nil {
		return fmt.Errorf("load selected MCP tools: %w", err)
	}
	bindings, err := newMCPBindings(toolSet)
	if err != nil {
		return fmt.Errorf("bind selected MCP tools: %w", err)
	}
	r.toolSet = toolSet
	r.capabilities = bindings
	tsk.Capabilities = append([]capabilities.Name(nil), bindings.names...)
	return nil
}

// executionUsage converts inference output to an aggregate usage delta.
func executionUsage(output *task.Output, execErr error) (usage models.Usage) {
	if output == nil {
		return usage
	}

	usage.Invocations = output.Usage.Invocations
	usage.Errors = 0
	if execErr != nil {
		usage.Errors = 1
	}
	if latency := output.Latency(); latency > 0 {
		usage.Latency.Update(latency)
	}
	if output.Usage.InputTokens > 0 {
		usage.InputTokens.Update(output.Usage.InputTokens)
	}
	if output.Usage.OutputTokens > 0 {
		usage.OutputTokens.Update(output.Usage.OutputTokens)
	}
	if output.Usage.TotalTokens > 0 {
		usage.TotalTokens.Update(output.Usage.TotalTokens)
	}
	if output.Usage.APICost > 0 {
		usage.APICost.Update(output.Usage.APICost)
	}
	if output.Usage.EnergyCost > 0 {
		usage.EnergyCost.Update(output.Usage.EnergyCost)
	}
	return usage
}

//=======================================================================
// Runner capabilities helpers
//=======================================================================

// resolveExecutionPolicy validates the task policy against runner attribution.
func (r *Runner) resolveExecutionPolicy(tsk *task.Task) error {
	if tsk == nil {
		return errors.New("task is required to resolve execution policy")
	}

	value, ok := tsk.Metadata[executionKindMetadataKey].(string)
	if !ok || value == "" {
		return errors.New("task execution kind is missing or invalid")
	}

	var kind executionKind
	switch models.ExecutionKind(value) {
	case models.ExecutionKindExperiment:
		kind = executionKindExperiment
	case models.ExecutionKindRelease:
		kind = executionKindRelease
	case models.ExecutionKindUsageOnly:
		kind = executionKindUsageOnly
	default:
		return fmt.Errorf("unknown task execution kind %q", value)
	}

	if r.kind != executionKindUnresolved && r.kind != kind {
		return fmt.Errorf("task execution kind %q conflicts with runner attribution", value)
	}
	r.kind = kind
	return nil
}

// prepareExperiment establishes experiment attribution and selected tools.
func (r *Runner) prepareExperiment(ctx context.Context, tsk *task.Task) error {
	if r.generation == nil {
		return errors.New("experiment runner has no generation")
	}
	if r.modelID.IsZero() {
		return errors.New("experiment runner has no model ID")
	}
	if err := r.prepareAttribution(tsk); err != nil {
		return err
	}

	providerConfig, err := r.gyro.resolveExperimentProvider(ctx, r.modelID)
	if err != nil {
		return fmt.Errorf("resolve experiment provider: %w", err)
	}
	tsk.Provider = providerConfig
	r.providerID = providerConfig.ID

	toolIDs := []mcp.ToolID(nil)
	if r.gyro.mcpTools.Selections != nil {
		toolIDs, err = r.gyro.mcpTools.Selections.ExperimentTools(ctx, r.generation.ExperimentID.ULID)
		if err != nil {
			return fmt.Errorf("load experiment MCP tool selection: %w", err)
		}
	}
	return r.bindTools(ctx, tsk, toolIDs)
}

// prepareRelease resolves the persisted release and its independent tool selection.
func (r *Runner) prepareRelease(ctx context.Context, tsk *task.Task) error {
	if tsk.ID.IsZero() {
		return errors.ErrNoReleaseID
	}

	release, err := r.gyro.db.RetrieveRelease(ctx, tsk.ID)
	if err != nil {
		return fmt.Errorf("retrieve release %s: %w", tsk.ID, err)
	}
	if release == nil {
		return fmt.Errorf("release %s was not found", tsk.ID)
	}

	r.generation = &models.Generation{
		ReleaseID: ulid.NullULID{ULID: release.ID, Valid: true},
	}
	if release.ProviderID.Valid {
		tsk.Provider = &provider.Config{ID: release.ProviderID.ULID}
	}
	if err := r.prepareAttribution(tsk); err != nil {
		return err
	}

	toolIDs := []mcp.ToolID(nil)
	if r.gyro.mcpTools.Selections != nil {
		toolIDs, err = r.gyro.mcpTools.Selections.ReleaseTools(ctx, release.ID)
		if err != nil {
			return fmt.Errorf("load release MCP tool selection: %w", err)
		}
	}
	if err := r.bindTools(ctx, tsk, toolIDs); err != nil {
		return err
	}
	return r.prepareProvider(ctx, tsk)
}
