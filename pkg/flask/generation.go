package flask

import (
	"context"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

var ErrRetryGenerationTask = errors.New("generation task failed and should be retried")

var aiFailureErrors = []error{
	ai.ErrModelNotFound, ai.ErrBadRequest, ai.ErrUnauthorized,
	ai.ErrInsufficientBalance, ai.ErrNotSupported,
}

// A generation task executes an inference request for a given run and test case and
// saves the result to the database. After the inference is successfully completed,
// the experiment is updated with the current status of the run.
type GenerationTask struct {
	RunID      ulid.ULID
	TestCaseID ulid.ULID
	LLM        *models.LLM
	flask      *Flask
	run        *models.Run
	testCase   *models.TestCase
	experiment *models.Experiment
	generation *models.Generation
}

// Ensure GenerationTask implements the radish.Task interface.
var _ radish.Task = (*GenerationTask)(nil)

// Do executes the generation task by performing the inference request and saving
// the result to the database. Any errors it returns will cause the task to be retried
// according to the retry policy defined when the task was enqueued. If the task does
// not return an error, it is assumed to have completed successfully, even though it
// could mean that the generation is in an error state.
//
// TODO: if we get to max retries we need to mark the generation as cancelled.
func (t *GenerationTask) Do(ctx context.Context) (err error) {
	// Fetch the run, testCase, and experiment from the database
	if err = t.fetchAssociations(ctx); err != nil {
		t.Log().Error().Err(err).Msg("could not fetch associations for generation task")
		return ErrRetryGenerationTask
	}

	// Get or create a generation record to indicate that the generation is procesing.
	// TODO: need get or create store method when we have Honu.
	// TODO: where do we get the output type from, the task or the test case?
	t.generation = &models.Generation{
		ExperimentID: t.experiment.ID,
		RunID:        t.run.ID,
		TestCaseID:   t.testCase.ID,
		Name:         t.testCase.Name,
		Status:       enum.TaskStatusRunning,
		ModelParams:  t.LLM.GetParameters(),
		OutputType:   t.testCase.OutputType,
	}
	t.generation.SetLLM(t.LLM)

	// Create the generation and close the writeable transaction.
	// This method will also update the run and experiment statuses.
	if err = t.createGeneration(ctx); err != nil {
		t.Log().Error().Err(err).Msg("could not create generation")
		return ErrRetryGenerationTask
	}

	// Render the prompt for the test case.
	// If the prompt cannot be rendered, then mark the generation as failed and do not
	// retry the generation task in the future.
	if t.generation.RenderedPrompt, err = t.experiment.Prompts.Render(t.testCase.InputContext); err != nil {
		t.Log().Warn().Err(err).Msg("could not construct context for generation")
		if err = t.generationFailed(ctx, err); err != nil {
			t.Log().Error().Err(err).Msg("could not mark generation as failed")
		}
		return nil
	}

	// Perform the inference for the test case. If we cannot reach the inference server
	// return an error to retry the task. If there is some other type of error that
	// requires manual intervention, then mark the generation as failed and do not
	// return an error to retry the task.
	if err = t.inference(ctx); err != nil {
		// These errors require manual intervention and should not be retried automatically.
		if errors.In(err, aiFailureErrors...) {
			t.Log().Warn().Err(err).Msg("generation failed due to inference error")
			if err = t.generationFailed(ctx, err); err != nil {
				t.Log().Error().Err(err).Msg("could not mark generation as failed")
			}
			return nil
		}

		// For any other kind of error, we should retry the task.
		// NOTE: we don't retry the task because the next retry will get or create the
		// same generation and update that generation record.
		return ErrRetryGenerationTask
	}

	// Update the generation in the database and mark its status as completed.
	t.generation.Status = enum.TaskStatusCompleted
	if err = t.flask.store.UpdateGeneration(ctx, t.generation); err != nil {
		// NOTE: if the generation cannot be updated, we retry the task in hopes that
		// another inference will update the generation record.
		t.Log().Error().Err(err).Msg("could not update generation after inference")
		return ErrRetryGenerationTask
	}

	// Update the experiment and run status with the new generation information.
	// NOTE: if this errors do not retry the generation task, hopefully another
	// inference will update the status of the run and experiment.
	if err = t.updateRunStatus(ctx); err != nil {
		t.Log().Error().Err(err).Msg("could not update run status after generation")
	}

	// Enqueue an NLP metrics task to score this Generation.
	t.flask.queue.Queue(&NLPGenerationMetricsTask{
		GenerationID: t.generation.ID,
		RunID:        t.RunID,
		flask:        t.flask,
	}, radish.WithRetries(3), radish.WithBackOff(backoff.NewExponentialBackOff()))

	// Success! Cleanup the task to free up memory.
	// NOTE: do not cleanup if the task has to be retried.
	t.Cleanup()
	return nil
}

func (t *GenerationTask) Log() *zerolog.Logger {
	var generationID string
	if t.generation != nil {
		generationID = t.generation.ID.String()
	}

	logger := log.With().
		Str("run_id", t.RunID.String()).
		Str("test_case_id", t.TestCaseID.String()).
		Str("generation_id", generationID).
		Str("task", "generation").
		Logger()
	return &logger
}

// Cleanup attempts to free up memory by setting all internal references to nil.
func (t *GenerationTask) Cleanup() {
	t.flask = nil
	t.run = nil
	t.testCase = nil
	t.generation = nil
	t.experiment = nil
	t.LLM = nil
}

// Fetch associations gathers the related models needed to execute the generation task.
func (t *GenerationTask) fetchAssociations(ctx context.Context) (err error) {
	// Cleanup any existing references to free up memory.
	t.run = nil
	t.testCase = nil
	t.experiment = nil

	var tx txn.Txn
	if tx, err = t.flask.store.Begin(false); err != nil {
		return err
	}
	defer tx.Rollback()

	if t.run, err = tx.GetRun(ctx, t.RunID); err != nil {
		return errors.Fmt("could not retrieve run %s: %w", t.RunID, err)
	}

	if t.testCase, err = tx.GetTestCase(ctx, t.TestCaseID); err != nil {
		return errors.Fmt("could not retrieve test case %s: %w", t.TestCaseID, err)
	}

	if t.experiment, err = tx.GetExperiment(ctx, t.run.ExperimentID); err != nil {
		return errors.Fmt("could not retrieve experiment %s: %w", t.run.ExperimentID, err)
	}

	return tx.Commit()
}

// Create generation and update all foreign key references for the generation.
func (t *GenerationTask) createGeneration(ctx context.Context) (err error) {
	var tx txn.Txn
	if tx, err = t.flask.store.Begin(true); err != nil {
		return err
	}
	defer tx.Rollback()

	// Create the generation record in the database.
	if err = tx.CreateGeneration(ctx, t.generation); err != nil {
		return errors.Fmt("could not create generation: %w", err)
	}

	// Refresh the experiment and run to ensure we have the latest data.
	if t.run, err = tx.GetRun(ctx, t.RunID); err != nil {
		return errors.Fmt("could not refresh run %s: %w", t.run.ID, err)
	}

	if t.experiment, err = tx.GetExperiment(ctx, t.experiment.ID); err != nil {
		return errors.Fmt("could not refresh experiment %s: %w", t.experiment.ID, err)
	}

	// Add the generation to the run and experiment.
	// NOTE: because ULIDs are time sortable, appending to the slice maintains sorted order.
	t.run.GenerationIDs = append(t.run.GenerationIDs, t.generation.ID)
	if err = tx.UpdateRun(ctx, t.run); err != nil {
		return errors.Fmt("could not update run with new generation: %w", err)
	}

	t.experiment.GenerationIDs = append(t.experiment.GenerationIDs, t.generation.ID)
	if err = tx.UpdateExperiment(ctx, t.experiment); err != nil {
		return errors.Fmt("could not update experiment with new generation: %w", err)
	}

	return tx.Commit()
}

// Perform an inference request using the LLM and the rendered prompt.
func (t *GenerationTask) inference(ctx context.Context) (err error) {
	opts := []ai.Option{
		ai.ReturnUsage(),
		ai.WithModelParams(t.generation.ModelParams),
		ai.WithAPIKey(t.LLM.APIKey()),
	}

	var response *ai.ChatResponse
	if response, err = t.flask.router.ChatComplete(ctx, t.LLM.Slug, t.generation.RenderedPrompt.Messages(), opts...); err != nil {
		return err
	}

	if len(response.Choices) == 0 {
		return ai.ErrNoCompletions
	}

	log.Debug().
		Str("generation_id", t.generation.ID.String()).
		Str("llm", t.LLM.Slug).
		Str("responseID", response.ID).
		Msg("inference completed successfully")

	// TODO: capture multiple generations here?
	t.generation.Output = response.Choices[0].Message.Content
	t.generation.InputTokens = response.Usage.InputTokens
	t.generation.OutputTokens = response.Usage.OutputTokens
	t.generation.TotalTokens = response.Usage.TotalTokens
	t.generation.InferenceStart = response.Usage.InferenceStart
	t.generation.Latency = response.Usage.InferenceEnd.Sub(response.Usage.InferenceStart)
	t.generation.APICost = response.Usage.APICost
	t.generation.EnergyCost = response.Usage.EnergyCost
	return nil
}

// If the generation failed, mark it as such in the database and update the experiment
// and run statuses since there won't be a retry, the run can be marked complete.
func (t *GenerationTask) generationFailed(ctx context.Context, genErr error) (err error) {
	t.generation.Status = enum.TaskStatusFailed
	t.generation.Error = genErr.Error()

	if err = t.flask.store.UpdateGeneration(ctx, t.generation); err != nil {
		return err
	}

	// Update the experiment and run status with the failure information.
	if err = t.updateRunStatus(ctx); err != nil {
		return err
	}
	return nil
}

// This method uses the Check methodology on the CheckExperimentStatusTask to update
// the status of the run and experiment based on the current state of the generations.
// It does not re-enqueue the check task, since this is part of the generation task
// and is not a stand alone run status check.
func (t *GenerationTask) updateRunStatus(ctx context.Context) (err error) {
	checkTask := &CheckExperimentStatusTask{
		RunID: t.run.ID,
		flask: t.flask,
	}
	return checkTask.Check(ctx)
}
