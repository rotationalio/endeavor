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
	"log/slog"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/mcp"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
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

// Init the gyro singleton with a store to handle database operations. If the gyro
// package is already initialized, it will be cleared and the new store will be used.
func Init(db *store.Store) error {
	gyroMu.Lock()
	defer gyroMu.Unlock()

	// Clear the original singleton to ensure the garbage collector can reclaim the memory.
	gyro = nil
	capabilities, _ := mcp.GetCapabilitiesFactory()
	gyro = &Gyro{db: db, capabilities: capabilities}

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

// Execute runs a Horizon task with the initialized Gyro singleton. Its runner
// resolves the persisted default provider when the task has none.
func Execute(ctx context.Context, input *horizon.Input, task *horizon.Task) (*horizon.Result, error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return nil, errors.ErrGyroNotInitialized
	}
	return gyro.Execute(ctx, input, task)
}

// ExecuteRelease executes a persisted release with the initialized Gyro singleton.
func ExecuteRelease(ctx context.Context, input *horizon.Input, release *models.Release) (*horizon.Result, error) {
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

// The Gyro type implements the Horizon Runner interface and encapsulates the database
// handling functionality. It can be tested directory or used through the gyro package
// level variables if initialized correctly.
type Gyro struct {
	db           *store.Store
	capabilities mcp.CapabilitiesFactory
}

// Execute the Horizon task against the input using the gyro runner.
func (g *Gyro) Execute(ctx context.Context, input *horizon.Input, task *horizon.Task) (result *horizon.Result, err error) {
	var (
		taskID   ulid.ULID
		taskSlug string
	)
	if task != nil {
		taskID = task.ID
		taskSlug = task.Slug
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.execute", trace.WithAttributes(
		attrs.ULID(resource.Task, taskID),
		attrs.Slug(resource.Task, taskSlug),
	))

	defer func() { spanEnd("gyro execution completed", err) }()

	return horizon.Run(ctx, input, task, &Runner{gyro: g})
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
	var task *horizon.Task
	if task, err = etc.Experiment.Horizon(); err != nil {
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

	var input *horizon.Input
	if input, err = etc.TestCaseVersion.Horizon(); err != nil {
		return runner.generation, err
	}

	if len(etc.TestCaseVersion.Attachments) > 0 {
		input.Attachments = make([]*horizon.Attachment, 0, len(etc.TestCaseVersion.Attachments))
		for _, media := range etc.TestCaseVersion.Attachments {
			attachment := &horizon.Attachment{
				MimeType: media.ContentType,
				Filename: media.Name,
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
	if _, err = horizon.Run(ctx, input, task, runner); err != nil {
		return runner.generation, err
	}
	return runner.generation, nil
}

// Execute the Endeavor [models.Release] against the input using the gyro runner.
func (g *Gyro) ExecuteRelease(ctx context.Context, input *horizon.Input, release *models.Release) (result *horizon.Result, err error) {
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

	var task *horizon.Task
	if err = release.Horizon.UnmarshalTo(&task); err != nil {
		return nil, err
	}

	// If the release has a provider use it for the task. The [Runner.Prepare]
	// method will resolve the [config.Provider] fields as long as there is an
	// ID set initially.
	if release.ProviderID.Valid {
		task.Provider = &config.Provider{ID: release.ProviderID.ULID}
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

	return horizon.Run(ctx, input, task, runner)
}

//============================================================================
// Gyro Runner
//============================================================================

type Runner struct {
	gyro                *Gyro                 // Reference to parent to access the store.
	inference           *client.Provider      // The provider client to use for inference.
	capabilities        capabilities.Provider // The request-scoped capability provider.
	generation          *models.Generation    // The generation row to save to the database.
	generationPersisted bool                  // Whether the generation row has already been written.
	inputContext        horizon.Context       // The API/test-case context used to render prompts.
}

var (
	_ horizon.Runner              = (*Runner)(nil)
	_ horizon.ContextPreProcessor = (*Runner)(nil)
)

// The prepare method will always be called first allowing the runner to get access
// to the task configuration and to perform any necessary setup. Task validation
// should occur at this step as in general, the runner should error as early as
// possible in the task flow.
//
// Gyro prepares the task by getting the provider and credentials from the database if
// not set on the task itself. It then ensures that a client exists for the provider.
func (r *Runner) Prepare(ctx context.Context, task *horizon.Task) (err error) {
	var attrOpt trace.SpanStartOption
	if task != nil {
		attrOpt = trace.WithAttributes(
			attrs.ULID(resource.Task, task.ID),
			attrs.Slug(resource.Task, task.Slug),
		)
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.prepare", attrOpt)
	defer func() { spanEnd("runner preparation completed", err) }()

	if err = task.Validate(); err != nil {
		return err
	}

	if task.Provider == nil || task.Provider.IsZero() {
		// Lookup the default provider from the database.
		if task.Provider, err = r.gyro.RetrieveDefaultProviderConfig(ctx); err != nil {
			return err
		}
	} else {
		// Resolve the provider configuration from the database.
		if err = r.gyro.ResolveProvider(ctx, task.Provider); err != nil {
			return err
		}
	}

	// Add the inference provider to the runner to perform inference tasks.
	if r.inference, err = client.NewProvider(*task.Provider); err != nil {
		return err
	}

	// Prepare the request-scoped provider for integration capabilities.
	if err = r.resolveCapabilities(ctx, task); err != nil {
		return err
	}

	// Only executions with an explicit Release or experiment association
	// persist generations.
	if r.generation != nil {
		r.generation.InputModality = modality.NullModality{Modality: task.Modalities.Input, Valid: !task.Modalities.Input.IsZero()}
		r.generation.OutputModality = modality.NullModality{Modality: task.Modalities.Output, Valid: !task.Modalities.Output.IsZero()}
	}
	return nil
}

// Store and preprocess the context before rendering the prompts.
func (r *Runner) PreProcess(context horizon.Context) (_ horizon.Context, err error) {
	r.inputContext = context
	if r.generation != nil {
		err = r.generation.Context.MarshalFrom(context)
	}
	if err != nil {
		return nil, err
	}
	return context, nil
}

// Execute an LLM generation or model inference request to the runner backend.
func (r *Runner) Generate(ctx context.Context, request *horizon.Request) (response *horizon.Response, err error) {
	var modelSlug string
	if request != nil {
		modelSlug = request.Model
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.generate", trace.WithAttributes(
		attrs.Slug(resource.Model, modelSlug),
	))

	defer func() { spanEnd("runner generation completed", err) }()

	if r.generation != nil && r.generation.ReleaseID.Valid && request != nil {
		// API callers send JSON that may not match the experiment's {{ .context }}
		// template. Use the request payload as the user prompt so the generation
		// page (and the model) see the caller's input.
		request.Input = fillReleaseUserPrompt(request.Input, r.inputContext)
	}

	if r.generation != nil {
		r.generation.Invocations.Int64++
		r.generation.Invocations.Valid = true

		// Store the rendered prompt on the generation row.
		if err = r.generation.Prompt.MarshalFrom(request.Input); err != nil {
			return nil, err
		}
	}

	// Execute the generation request.
	if response, err = r.inference.Generate(ctx, request); err != nil {
		// If a generation error occurs (and only a generation error), then store that
		// error on the generation row so that it is visible in the front-end UI.
		if r.generation != nil {
			r.generation.Error = sql.NullString{String: err.Error(), Valid: true}
			if r.generationPersisted || r.generation.Invocations.Int64 > 1 {
				return response, err
			}

			persistCtx, _, persistEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.persist_error_generation")
			dberr := r.gyro.db.CreateGeneration(persistCtx, r.generation)
			persistEnd("error generation persistence completed", dberr)
			if dberr != nil {
				rlog.ErrorAttrs(ctx, "failed to store generation error", slog.Any("error", dberr))
			} else {
				r.generationPersisted = true
				usageCtx, _, usageEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.record_error_usage", trace.WithAttributes(attrs.Slug(resource.Model, request.Model)))
				uerr := r.gyro.db.RecordUsage(usageCtx, r.generation, r.inference.Config().ID.String(), request.Model)
				usageEnd("error generation usage recorded", uerr)
				if uerr != nil {
					rlog.ErrorAttrs(ctx, "failed to record generation error usage", slog.Any("error", uerr))
				}
			}
		}
	}
	return response, err
}

// The finalize method will always be called last allowing the runner to perform any
// necessary cleanup or modify the results of the task execution.
//
// Gyro saves the generation to the database as part of the finalization process.
func (r *Runner) Finalize(ctx context.Context, result *horizon.Result) (err error) {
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
	if err = r.generation.Model.MarshalFrom(result.LLM); err != nil {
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

	// Record the usage of the generation; we do this in a separate transaction
	// so that we ensure the generation and its attachments are committed before
	// we record usage and that a usage recording failure does not cause a
	// failure to persist the generation.
	usageCtx, _, usageEnd := teltrace.StartSpan(ctx, tracer, "gyro.runner.record_usage",
		trace.WithAttributes(attrs.Slug(resource.Model, result.LLM.Slug)))

	err = r.gyro.db.RecordUsage(usageCtx, r.generation, r.inference.Config().ID.String(), result.LLM.Slug)
	usageEnd("generation usage recorded", err)
	return err
}

const missingTemplateValue = "<no value>"

// fillReleaseUserPrompt uses the API request context as the user prompt when
// rendering produced an empty or missing user message (common when callers send
// JSON that does not include the experiment template's "context" key).
func fillReleaseUserPrompt(messages []horizon.Message, ctx horizon.Context) []horizon.Message {
	if len(ctx) == 0 {
		return messages
	}
	text, err := ctx.String()
	if err != nil || strings.TrimSpace(text) == "" {
		return messages
	}

	out := make([]horizon.Message, len(messages))
	copy(out, messages)
	foundUser := false
	for i := range out {
		if out[i].Role != horizon.RoleUser {
			continue
		}
		foundUser = true
		if isBlankRenderedPrompt(out[i].Content) {
			out[i].Content = text
		}
	}
	if !foundUser {
		out = append(out, horizon.Message{Role: horizon.RoleUser, Content: text})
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
