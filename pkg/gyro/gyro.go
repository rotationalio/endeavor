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
	"strings"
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
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/provider"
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

// Execute runs a Horizon task with the initialized Gyro singleton. Its runner
// resolves the persisted default provider when the task has none.
func Execute(ctx context.Context, input *task.Input, task *task.Task) (*task.Output, error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return nil, errors.ErrGyroNotInitialized
	}
	return gyro.Execute(ctx, input, task)
}

// ExecuteRelease executes a persisted release with the initialized Gyro singleton.
func ExecuteRelease(ctx context.Context, input *task.Input, release *models.Release) (*task.Output, error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return nil, errors.ErrGyroNotInitialized
	}
	return gyro.ExecuteRelease(ctx, input, release)
}

type generationTitleKey struct{}

// WithGenerationTitle stores a generation title on the context. HTTP execution
// uses this to pass the gimlet request ID so a release generation can be linked
// back to logs and traces for the same API call.
func WithGenerationTitle(ctx context.Context, title string) context.Context {
	if title == "" {
		return ctx
	}
	return context.WithValue(ctx, generationTitleKey{}, title)
}

// GenerationTitle returns the generation title previously stored on ctx, if any.
func GenerationTitle(ctx context.Context) string {
	title, _ := ctx.Value(generationTitleKey{}).(string)
	return title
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

// Execute the Horizon task against the input using the gyro runner.
func (g *Gyro) Execute(ctx context.Context, input *task.Input, t *task.Task) (result *task.Output, err error) {
	var (
		taskID   ulid.ULID
		taskSlug string
	)
	if t != nil {
		taskID = t.ID
		taskSlug = t.Slug
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.execute", trace.WithAttributes(
		attrs.ULID(resource.Task, taskID),
		attrs.Slug(resource.Task, taskSlug),
	))

	defer func() { spanEnd("gyro execution completed", err) }()

	return horizon.Run(ctx, input, t, &Runner{gyro: g})
}

// Execute the Endeavor experiment against the input using the gyro runner.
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
	if etc.Experiment == nil || etc.TestCaseVersion == nil || etc.TestCase == nil || etc.Experiment.Model == nil {
		return nil, errors.ErrCannotExecuteExperiment
	}

	// Create the runner with the gyro reference.
	runner := &Runner{gyro: g}
	var t *task.Task
	if t, err = etc.Experiment.Horizon(); err != nil {
		return nil, err
	}

	// Ensure that the generation row is created with the experiment ID.
	runner.generation = &models.Generation{
		ExperimentID: ulid.NullULID{ULID: etc.Experiment.ID, Valid: !etc.Experiment.ID.IsZero()},
	}

	// Add the title from the test case if available.
	if etc.TestCase != nil && etc.TestCase.Title != "" {
		runner.generation.Title = sql.NullString{String: etc.TestCase.Title, Valid: true}
	}

	var input *task.Input
	if input, err = etc.TestCaseVersion.Horizon(); err != nil {
		return runner.generation, err
	}

	if len(etc.TestCaseVersion.Attachments) > 0 {
		input.Attachments = make([]*attachments.Attachment, 0, len(etc.TestCaseVersion.Attachments))
		for _, media := range etc.TestCaseVersion.Attachments {
			attachment := &attachments.Attachment{
				ContentType: media.ContentType.String(),
				Filename:    media.Name,
			}

			// Create the grant URL for the media attachment.
			// TODO: Should this be configurable?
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

	// The ExperimentGenerator does not need the result of the horizon run since the
	// Gyro runner will save the generation to the database. The ID of the generation
	// is returned to the caller to allow the ExperimentGenerator to track the
	// generation. This is returned even on error
	if _, err = horizon.Run(ctx, input, t, runner); err != nil {
		return runner.generation, err
	}
	return runner.generation, nil
}

// Execute the Endeavor [models.Release] against the input using the gyro runner.
func (g *Gyro) ExecuteRelease(ctx context.Context, input *task.Input, release *models.Release) (result *task.Output, err error) {
	var releaseID ulid.ULID
	if release != nil {
		releaseID = release.ID
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.execute_release", trace.WithAttributes(
		attrs.ULID(resource.Release, releaseID),
	))

	defer func() { spanEnd("release execution completed", err) }()

	if release.ID.IsZero() {
		return nil, errors.ErrNoReleaseID
	}

	var t *task.Task
	if err = release.Horizon.UnmarshalTo(&t); err != nil {
		return nil, err
	}

	// If the release has a provider use it for the task. The [Runner.Prepare]
	// method will resolve the [config.Provider] fields as long as there is an
	// ID set initially.
	if release.ProviderID.Valid {
		t.Provider = &provider.Config{ID: release.ProviderID.ULID}
	}

	// Ensure that the generation row is created with the release ID.
	generation := &models.Generation{ReleaseID: ulid.NullULID{ULID: release.ID, Valid: true}}
	// Title is the HTTP request ID from gimlet logging so the generation can be
	// linked back to logs and traces for the same API call.
	if title := GenerationTitle(ctx); title != "" {
		generation.Title = sql.NullString{String: title, Valid: true}
	}
	runner := &Runner{
		gyro:       g,
		generation: generation,
	}

	return horizon.Run(ctx, input, t, runner)
}

//============================================================================
// Gyro Runner Factory
//============================================================================

type runnerFactory struct {
	gyro *Gyro
}

var _ horizon.RunnerFactory = (*runnerFactory)(nil)

func (f *runnerFactory) NewRunner(_ context.Context) (task.Runner, error) {
	return &Runner{gyro: f.gyro}, nil
}

//============================================================================
// Gyro Runner
//============================================================================

type Runner struct {
	gyro                *Gyro              // Reference to parent to access the store.
	inference           provider.Provider  // The provider client to use for inference.
	generation          *models.Generation // The generation row to save to the database.
	generationPersisted bool               // Whether the generation row has already been written.
	inputContext        prompts.Context    // The API/test-case context used to render prompts.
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
// not set on the task itself. It then ensures that a client exists for the provider.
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

	// Add the inference provider to the runner to perform inference tasks.
	if r.inference, err = provider.New(*t.Provider); err != nil {
		return err
	}

	// Only executions with an explicit Release or experiment association
	// persist generations.
	if r.generation != nil {
		r.generation.InputModality = modality.NullModality{Modality: t.Input.Modality, Valid: !t.Input.Modality.IsZero()}
		r.generation.OutputModality = modality.NullModality{Modality: t.Output.Modality, Valid: !t.Output.Modality.IsZero()}
	}
	return nil
}

// Store and preprocess the context before rendering the prompts.
func (r *Runner) ProcessContext(context prompts.Context) (_ prompts.Context, err error) {
	r.inputContext = context
	if r.generation != nil {
		err = r.generation.Context.MarshalFrom(context)
	}
	if err != nil {
		return nil, err
	}
	return context, nil
}

// The finalize method will always be called last allowing the runner to perform any
// necessary cleanup or modify the results of the task execution.
//
// Gyro saves the generation to the database as part of the finalization process.
func (r *Runner) Finalize(ctx context.Context, result *task.Output, execErr error) (err error) {
	var (
		releaseID    ulid.ULID
		experimentID ulid.ULID
	)
	if r.generation != nil {
		if r.generation.ReleaseID.Valid {
			releaseID = r.generation.ReleaseID.ULID
		}
		if r.generation.ExperimentID.Valid {
			experimentID = r.generation.ExperimentID.ULID
		}
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.finalize", trace.WithAttributes(
		attrs.ULID(resource.Release, releaseID),
		attrs.ULID(resource.Experiment, experimentID),
	))

	defer func() { spanEnd("runner finalization completed", err) }()

	if r.generation == nil {
		return nil
	}

	if r.generation.OutputText, err = outputText(result.Output); err != nil {
		return err
	}

	// Store the model configuration
	if err = r.generation.Model.MarshalFrom(result.Model); err != nil {
		return err
	}

	// Save the result information on the generation row.
	latency := result.Finished.Sub(result.Started)
	r.generation.Started = fields.Time(result.Started)
	r.generation.Latency = sql.NullInt64{Int64: int64(latency), Valid: latency > 0}

	// TODO: retrieve r.generation.TokenUsage JSONB from the result if available.
	r.generation.Invocations = sql.NullInt64{Int64: int64(result.Usage.Invocations), Valid: result.Usage.Invocations > 0}
	r.generation.ToolCalls = sql.NullInt64{Int64: int64(result.Usage.ToolCalls), Valid: result.Usage.ToolCalls > 0}
	r.generation.InputTokens = sql.NullInt64{Int64: int64(result.Usage.InputTokens), Valid: result.Usage.InputTokens > 0}
	r.generation.OutputTokens = sql.NullInt64{Int64: int64(result.Usage.OutputTokens), Valid: result.Usage.OutputTokens > 0}
	r.generation.TotalTokens = sql.NullInt64{Int64: int64(result.Usage.TotalTokens), Valid: result.Usage.TotalTokens > 0}

	// TODO: retrieve r.generation.EnergyUsage JSONB from the result if available.
	r.generation.APICost = sql.NullFloat64{Float64: result.Usage.APICost, Valid: result.Usage.APICost > 0}
	r.generation.EnergyCost = sql.NullFloat64{Float64: result.Usage.EnergyCost, Valid: result.Usage.EnergyCost > 0}

	// TODO: store the actions log as part of the generation explanation and audit log. For tool calling actions entries
	// we will need to tap into the tool calling loop, possibly like we do with the

	// Persist the generation and its attachments together.
	if err = r.gyro.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) (terr error) {
		_, _, persistEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.persist_generation")

		defer func() { persistEnd("generation persistence completed", terr) }()

		if _, terr = tx.CreateGeneration(r.generation); terr != nil {
			return terr
		}
		r.generationPersisted = true

		// TODO: add media attachments

		return nil
	}); err != nil {
		return err
	}

	// TODO: Record generation usage.
	// Record the usage of the generation; we do this in a separate transaction
	// so that we ensure the generation and its attachments are committed before
	// we record usage and that a usage recording failure does not cause a
	// failure to persist the generation.
	/*
		usageCtx, _, usageEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.record_usage",
			trace.WithAttributes(attrs.Slug(resource.Model, result.Model.Slug)))

		err = r.gyro.db.RecordUsage(usageCtx, r.generation, r.inference.Config().ID.String(), result.Model.Slug)
		usageEnd("generation usage recorded", err)
	*/
	return err
}

const missingTemplateValue = "<no value>"

// fillReleaseUserPrompt uses the API request context as the user prompt when
// rendering produced an empty or missing user message (common when callers send
// JSON that does not include the experiment template's "context" key).
func fillReleaseUserPrompt(messages []prompts.Prompt, ctx prompts.Context) []prompts.Prompt {
	if len(ctx) == 0 {
		return messages
	}
	text, err := ctx.String()
	if err != nil || strings.TrimSpace(text) == "" {
		return messages
	}

	out := make([]prompts.Prompt, len(messages))
	copy(out, messages)
	foundUser := false
	for i := range out {
		if out[i].Role != prompts.RoleUser {
			continue
		}
		foundUser = true
		if isBlankRenderedPrompt(out[i].Content) {
			out[i].Content = text
		}
	}
	if !foundUser {
		out = append(out, prompts.Prompt{Role: prompts.RoleUser, Content: text})
	}
	return out
}

func isBlankRenderedPrompt(content string) bool {
	s := strings.TrimSpace(content)
	return s == "" || s == missingTemplateValue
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
