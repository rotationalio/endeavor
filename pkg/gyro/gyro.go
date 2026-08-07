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
	"sync"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// Global accessors for a gyro singleton.
var (
	gyroMu sync.RWMutex
	gyro   *Gyro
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
	gyro = &Gyro{db: db}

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

// Execute the Horizon task against the input using the gyro runner.
func Exec(ctx context.Context, input *horizon.Input, task *horizon.Task) (result *horizon.Result, err error) {
	gyroMu.RLock()
	defer gyroMu.RUnlock()

	if gyro == nil {
		return nil, errors.ErrGyroNotInitialized
	}

	return gyro.Execute(ctx, input, task)
}

//============================================================================
// Gyro Runner
//============================================================================

// The Gyro type implements the Horizon Runner interface and encapsulates the database
// handling functionality. It can be tested directory or used through the gyro package
// level variables if initialized correctly.
type Gyro struct {
	db *store.Store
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

type Runner struct {
	gyro       *Gyro              // Reference to parent to access the store
	provider   *client.Provider   // The provider client to use for inference (should be a pointer to avoid copying)
	generation *models.Generation // The generation row to save to the database
}

var (
	_ horizon.Runner              = (*Runner)(nil)
	_ horizon.ContextPreProcessor = (*Runner)(nil)
)

// Execute the Horizon task against the input using the gyro runner.
func (g *Gyro) Execute(ctx context.Context, input *horizon.Input, task *horizon.Task) (result *horizon.Result, err error) {
	return horizon.Run(ctx, input, task, &Runner{gyro: g})
}

// Execute the Endeavor experiment against the input using the gyro runner.
func (g *Gyro) ExecuteExperiment(ctx context.Context, etc *models.ExperimentTestCase) (generation *models.Generation, err error) {
	// Check if the experiment test case can be executed.
	if etc.Experiment == nil || etc.TestCaseVersion == nil || etc.TestCase == nil || etc.Experiment.Model == nil {
		return nil, errors.ErrCannotExecuteExperiment
	}

	// Create the runner with the gyro reference.
	runner := &Runner{gyro: g}
	task := etc.Experiment.Horizon()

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

	// The ExperimentGenerator does not need the result of the horizon run since the
	// Gyro runner will save the generation to the database. The ID of the generation
	// is returned to the caller to allow the ExperimentGenerator to track the
	// generation. This is returned even on error
	if _, err = horizon.Run(ctx, input, task, runner); err != nil {
		return runner.generation, err
	}
	return runner.generation, nil
}

// Execute the Endeavor task release against the input using the gyro runner.
func (g *Gyro) ExecuteTask(ctx context.Context, input *horizon.Input, release *models.TaskVersion) (result *horizon.Result, err error) {
	var task *horizon.Task
	if err = release.Horizon.UnmarshalTo(&task); err != nil {
		return nil, err
	}

	// Ensure that the generation row is created with the task version ID and the
	// associated experiment ID (if available).
	runner := &Runner{gyro: g}
	runner.generation = &models.Generation{
		TaskVersionID: ulid.NullULID{ULID: release.ID, Valid: !release.ID.IsZero()},
		ExperimentID:  release.ExperimentID,
	}

	return horizon.Run(ctx, input, task, runner)
}

// The prepare method will always be called first allowing the runner to get access
// to the task configuration and to perform any necessary setup. Task validation
// should occur at this step as in general, the runner should error as early as
// possible in the task flow.
//
// Gyro prepares the task by getting the provider and credentials from the database if
// not set on the task itself. It then ensures that a client exists for the provider.
func (r *Runner) Prepare(ctx context.Context, task *horizon.Task) (err error) {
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

	// Add the provider to the runner to perform inference tasks.
	if r.provider, err = client.NewProvider(*task.Provider); err != nil {
		return err
	}

	// Only executions with an explicit task-version or experiment association
	// persist generations.
	if r.generation != nil {
		r.generation.InputModality = modality.NullModality{Modality: task.Modalities.Input, Valid: !task.Modalities.Input.IsZero()}
		r.generation.OutputModality = modality.NullModality{Modality: task.Modalities.Output, Valid: !task.Modalities.Output.IsZero()}
	}
	return nil
}

// Store and preprocess the context before rendering the prompts.
func (r *Runner) PreProcess(context horizon.Context) (_ horizon.Context, err error) {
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
	if r.generation != nil {
		// Store the rendered prompt on the generation row.
		if err = r.generation.Context.MarshalFrom(request.Input); err != nil {
			return nil, err
		}
	}

	// Execute the generation request.
	if response, err = r.provider.Generate(ctx, request); err != nil {
		// If a generation error occurs (and only a generation error), then store that
		// error on the generation row so that it is visible in the front-end UI.
		if r.generation != nil {
			r.generation.Error = sql.NullString{String: err.Error(), Valid: true}
			if dberr := r.gyro.db.CreateGeneration(ctx, r.generation); dberr != nil {
				rlog.ErrorContext(ctx, "failed to store generation error", slog.Any("error", dberr))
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

	// TODO: retrieve token usages from the result if available.
	r.generation.InputTokens = sql.NullInt64{Int64: int64(result.Usage.InputTokens), Valid: result.Usage.InputTokens > 0}
	r.generation.OutputTokens = sql.NullInt64{Int64: int64(result.Usage.OutputTokens), Valid: result.Usage.OutputTokens > 0}
	r.generation.TotalTokens = sql.NullInt64{Int64: int64(result.Usage.TotalTokens), Valid: result.Usage.TotalTokens > 0}

	// TODO: retrieve energy usage from the result if available.
	r.generation.APICost = sql.NullFloat64{Float64: result.Usage.APICost, Valid: result.Usage.APICost > 0}
	r.generation.EnergyCost = sql.NullFloat64{Float64: result.Usage.EnergyCost, Valid: result.Usage.EnergyCost > 0}

	// TODO: store the actions log as part of the generation explanation and audit log.

	// Save the generation, its attachments, and usages to the database.
	return r.gyro.db.WithTx(ctx, &sql.TxOptions{ReadOnly: false}, func(tx *store.Txn) (terr error) {
		if _, terr = tx.CreateGeneration(r.generation); terr != nil {
			return terr
		}

		return nil
	})
}

// outputText converts a Horizon result into the text stored on a generation.
// Structured JSON results are represented by horizon as json.RawMessage, while
// plain text results are represented as strings.
// TODO: handle this better, probably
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
