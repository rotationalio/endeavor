/*
Package gyro provides the primary Horizon runner for the Endeavor platform.

Gyroscopes provide pilots with a constant, reliable reference of the Earth's horizon,
and this package provides a single entry point to Horizon inferences, ensuring ensuring
a constant, reliable reference to all AI operations.

This package is implemented as a module singleton so that all external packages can
call it directly. It needs to be initialized with a store to handle database operations,
and once done, it will be used to execute all inferencing in Endeavor.
*/
package gyro

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon"
	"go.rtnl.ai/horizon/attachments"
	horizonconfig "go.rtnl.ai/horizon/config"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Global accessors for a gyro singleton.
var (
	gyroMu sync.RWMutex
	gyro   *Gyro
	tracer = otel.Tracer("go.rtnl.ai/endeavor/gyro")
)

//============================================================================
// Package Functions
//============================================================================

// Init the gyro singleton. If initialization fails, the existing singleton is
// left unchanged.
func Init(db *store.Store) (err error) {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	capabilities, _ := mcp.GetCapabilitiesFactory()
	g := &Gyro{db: db, capabilities: capabilities}
	if g.horizon, err = horizon.New(&runnerFactory{gyro: g}); err != nil {
		return err
	}
	gyro = g

	// Register the gyro task workers (note this will happen the first call using sync.Once)
	registerWorkers()
	return nil
}

// Shutdown clears the gyro singleton and resets its task worker registration so a
// subsequent server initialization can register workers with a new Daikon instance.
func Shutdown() {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	// Clear the singleton to ensure the garbage collector can reclaim the memory.
	gyro = nil
	registerOnce = sync.Once{}
}

// Close is a backward-compatible alias for Shutdown.
func Close() {
	Shutdown()
}

// Horizon returns the initialized singleton's shared Horizon for embedded execution
// and HTTP handling.
func Horizon() (*horizon.Horizon, error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return nil, errors.ErrGyroNotInitialized
	}
	return gyro.horizon, nil
}

// HandleHTTP dispatches the request to the shared Horizon handler.
func HandleHTTP(w http.ResponseWriter, r *http.Request) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	gyro.horizon.Handler().ServeHTTP(w, r)
}

// Add a task to the shared Horizon handler.
func AddTask(route string, task *task.Task) {
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	gyroMu.Lock()
	defer gyroMu.Unlock()

	gyro.horizon.Handler().Router().Insert(route, task)
}

// Remove a task from the shared Horizon handler.
func RemoveTask(route string) {
	if gyro == nil {
		panic(errors.ErrGyroNotInitialized)
	}

	gyroMu.Lock()
	defer gyroMu.Unlock()

	gyro.horizon.Handler().Router().Remove(route)
}

//============================================================================
// Gyro
//============================================================================

// Gyro owns the shared Horizon and Endeavor's execution dependencies.
type Gyro struct {
	db           *store.Store
	horizon      *horizon.Horizon
	capabilities mcp.CapabilitiesFactory
}

// ExecuteExperiment prepares an experiment, runs it through the shared Horizon,
// and persists its generation independently of the factory-created runner.
func (g *Gyro) ExecuteExperiment(ctx context.Context, etc *models.ExperimentTestCase) (generation *models.Generation, err error) {
	var experimentID ulid.ULID
	if etc != nil && etc.Experiment != nil {
		experimentID = etc.Experiment.ID
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.execute_experiment", trace.WithAttributes(
		attrs.ULID(resource.Experiment, experimentID),
	))
	defer func() { spanEnd("experiment execution completed", err) }()

	// Check if the experiment test case can be executed.
	if etc == nil || etc.Experiment == nil || etc.TestCaseVersion == nil || etc.TestCase == nil || etc.Experiment.Model == nil {
		return nil, errors.ErrCannotExecuteExperiment
	}

	// Check if the context is canceled before proceeding.
	if err = ctx.Err(); err != nil {
		return nil, err
	}

	// Load the Horizon configuration to retrieve the finalization time.
	conf, err := horizonconfig.Get()
	if err != nil {
		return nil, fmt.Errorf("load Horizon configuration: %w", err)
	}
	finalizationTimeout := conf.FinalizeTimeout

	// Resolve the Horizon task from the experiment.
	var t *task.Task
	if t, err = etc.Experiment.Horizon(); err != nil {
		return nil, err
	}

	// Ensure that the generation row is created with the experiment ID.
	generation = &models.Generation{
		ExperimentID: ulid.NullULID{ULID: etc.Experiment.ID, Valid: !etc.Experiment.ID.IsZero()},
	}

	// Add the title from the test case if available.
	if etc.TestCase != nil && etc.TestCase.Title != "" {
		generation.Title = sql.NullString{String: etc.TestCase.Title, Valid: true}
	}

	// Resolve the Horizon input from the test case version.
	var input *task.Input
	if input, err = etc.TestCaseVersion.Horizon(); err != nil {
		return nil, err
	}

	// Add attachments from the test case version if available.
	if len(etc.TestCaseVersion.Attachments) > 0 {
		input.Attachments = make([]*attachments.Attachment, 0, len(etc.TestCaseVersion.Attachments))
		for _, media := range etc.TestCaseVersion.Attachments {
			attachment := &attachments.Attachment{
				ContentType: media.ContentType.String(),
				Filename:    media.Name,
			}

			// Create the grant URL for the media attachment.
			// TODO: Should the request properties (time, uses) be configurable?
			req := mediaserve.IssueRequest{
				MediaID: media.ID,
				TTL:     time.Minute * 2,
				MaxUses: 1,
			}
			if attachment.URL, err = mediaserve.Issue(ctx, req); err != nil {
				return nil, err
			}
			input.Attachments = append(input.Attachments, attachment)
		}
	}

	// Set the input context and model from the Horizon task.
	if input != nil {
		if err = generation.Context.MarshalFrom(input.Context); err != nil {
			return nil, err
		}
	}

	// Set the model from the Horizon task.
	if err = generation.Model.MarshalFrom(t.Model); err != nil {
		return nil, err
	}

	// Set the input and output modality from the Horizon task.
	if t.Input != nil {
		generation.InputModality = modality.NullModality{Modality: t.Input.Modality, Valid: !t.Input.Modality.IsZero()}
	}
	if t.Output != nil {
		generation.OutputModality = modality.NullModality{Modality: t.Output.Modality, Valid: !t.Output.Modality.IsZero()}
	}

	// Execute the Horizon task and handle the result.

	var (
		result     *task.Output
		execErr    error
		providerID ulid.ULID
	)

	started := time.Now()
	if t.Provider, execErr = g.resolveExperimentProvider(ctx, etc.Experiment.Model.ID); execErr != nil {
		// Provider preparation failed so we'll skip even trying to run the
		// task and create an artificial result.
		result = &task.Output{Started: started, Finished: time.Now()}
	} else {
		providerID = t.Provider.ID
		result, execErr = g.horizon.Run(ctx, input, t)
		if result == nil {
			// Horizon rejected the run before execution started; no generation
			// was produced and no runner finalization took place.
			return nil, execErr
		}
		result.Started = started
	}

	// Use a fresh deadline based on the finalization timeout of horizon because
	// effectively we're doing that here for one-off Experiment executions.
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finalizationTimeout)
	defer cancel()
	return g.persistGeneration(persistCtx, generation, result, execErr, providerID, etc.Experiment.Model.ID)
}

//============================================================================
// Gyro Runner Factory
//============================================================================

type runnerFactory struct {
	gyro *Gyro
}

var _ horizon.RunnerFactory = (*runnerFactory)(nil)

func (f *runnerFactory) NewRunner(context.Context) (task.Runner, error) {
	return &Runner{gyro: f.gyro}, nil
}

//============================================================================
// Gyro Runner
//============================================================================

type Runner struct {
	gyro       *Gyro
	providerID ulid.ULID
	modelID    ulid.ULID
	generation *models.Generation // Release state only; experiments persist in ExecuteExperiment.
}

var (
	_ horizon.Runner           = (*Runner)(nil)
	_ horizon.ContextProcessor = (*Runner)(nil)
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

// persistGeneration returns a generation only after its transaction commits,
// including when the subsequent accounting transaction fails. The caller owns
// the persistence deadline: Horizon supplies it to Finalize, while experiments
// create their own cancellation-independent deadline after Run returns. The
// returned error includes execErr and any persistence/accounting failure.
func (g *Gyro) persistGeneration(ctx context.Context, generation *models.Generation, result *task.Output, execErr error, providerID, modelID ulid.ULID) (persisted *models.Generation, err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.persist_generation", trace.WithAttributes(
		attrs.ULID(resource.Release, generation.ReleaseID.ULID),
		attrs.ULID(resource.Experiment, generation.ExperimentID.ULID),
	))
	defer func() {
		spanEnd("generation persistence completed", err)
		if err != nil {
			err = &finalizationError{err}
		}
		err = errors.Join(execErr, err)
	}()

	if execErr != nil {
		generation.Error = sql.NullString{String: execErr.Error(), Valid: true}
	}
	if result == nil {
		result = &task.Output{}
	}
	if generation.OutputText, err = outputText(result.Output); err != nil {
		return nil, err
	}
	if result.Model.Slug != "" {
		if err = generation.Model.MarshalFrom(result.Model); err != nil {
			return nil, err
		}
	}

	// TODO: The next tagged Horizon replaces Output.Messages with Messages()
	// backed by its actions log. Apply Endeavor's message filtering here then;
	// the pinned version currently filters messages via Horizon configuration
	// so we need to filter them here instead after that is removed.
	if err = generation.Prompt.MarshalFrom(result.Messages); err != nil {
		return nil, err
	}

	latency := result.Latency()
	generation.Started = fields.Time(result.Started)
	generation.Latency = sql.NullInt64{Int64: int64(latency), Valid: latency > 0}

	// TODO: retrieve generation.TokenUsage JSONB from the result if available.
	generation.Invocations = sql.NullInt64{Int64: int64(result.Usage.Invocations), Valid: true}
	generation.ToolCalls = sql.NullInt64{Int64: int64(result.Usage.ToolCalls), Valid: true}
	generation.InputTokens = sql.NullInt64{Int64: int64(result.Usage.InputTokens), Valid: result.Usage.InputTokens > 0}
	generation.OutputTokens = sql.NullInt64{Int64: int64(result.Usage.OutputTokens), Valid: result.Usage.OutputTokens > 0}
	generation.TotalTokens = sql.NullInt64{Int64: int64(result.Usage.TotalTokens), Valid: result.Usage.TotalTokens > 0}

	// TODO: retrieve generation.EnergyUsage JSONB from the result if available.
	generation.APICost = sql.NullFloat64{Float64: result.Usage.APICost, Valid: result.Usage.APICost > 0}
	generation.EnergyCost = sql.NullFloat64{Float64: result.Usage.EnergyCost, Valid: result.Usage.EnergyCost > 0}

	if err = g.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) error {
		_, err := tx.CreateGeneration(generation)
		// TODO: Persist generation media attachments in the same transaction.
		return err
	}); err != nil {
		// CreateGeneration may assign an ID before the transaction fails.
		generation.ID = ulid.Zero
		return nil, fmt.Errorf("persist generation: %w", err)
	}

	var providerRef, modelRef string
	if !providerID.IsZero() {
		providerRef = providerID.String()
	}
	if !modelID.IsZero() {
		modelRef = modelID.String()
	} else if providerRef != "" {
		modelRef = result.Model.Slug
	}
	usageCtx, _, usageEnd := teltrace.StartSpan(ctx, tracer, "gyro.record_usage")
	err = g.db.RecordUsage(usageCtx, generation, providerRef, modelRef)
	usageEnd("generation usage recorded", err)
	if err != nil {
		return generation, fmt.Errorf("record generation usage: %w", err)
	}
	return generation, nil
}

// outputText converts a Horizon result into the text stored on a generation.
// Structured JSON results are represented by horizon as json.RawMessage, while
// plain text results are represented as strings.
func outputText(output any) (sql.NullString, error) {
	if output == nil {
		return sql.NullString{}, nil
	}

	switch output := output.(type) {
	case string:
		return sql.NullString{String: output, Valid: true}, nil
	case json.RawMessage:
		return sql.NullString{String: string(output), Valid: true}, nil
	case []byte:
		return sql.NullString{String: string(output), Valid: true}, nil
	default:
		data, err := json.Marshal(output)
		if err != nil {
			return sql.NullString{}, err
		}
		return sql.NullString{String: string(data), Valid: true}, nil
	}
}
