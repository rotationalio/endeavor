package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/enum"
	utilerr "github.com/rotationalio/endeavor/pkg/errors"
	"github.com/rotationalio/endeavor/pkg/inference/ai"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/rotationalio/endeavor/pkg/web/htmx"
	"github.com/rotationalio/endeavor/pkg/web/scene"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

func (s *Server) ListRuns(c *gin.Context) {
	var (
		err    error
		in     *api.RunListQuery
		taskID ulid.ULID
		cursor *models.ULIDCursor
		page   *models.RunPage
		out    *api.RunList
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Parse the URL parameters from the input request
	in = &api.RunListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse run list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of runs from the store
	if page, err = s.store.ListRuns(c.Request.Context(), taskID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list runs"))
		return
	}

	// Convert the run page to an API response
	if out, err = api.NewRunList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process run list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/runs/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) createTaskRun(ctx context.Context, tx txn.Txn, taskID ulid.ULID) (err error) {
	// Retrieve the task to create the run for
	var task *models.Task
	if task, err = tx.GetTask(ctx, taskID); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}

	// Create a new run for each experiment
	for _, experimentID := range task.ExperimentIDs {
		var experiment *models.Experiment
		if experiment, err = tx.GetExperiment(ctx, experimentID); err != nil {
			if errors.Is(err, dberr.ErrNotFound) {
				return ErrNotFound
			}
			return err
		}

		if err = s.createExperimentRun(ctx, tx, experiment); err != nil {
			return err
		}
	}

	return nil
}

// This function handles the process of creating a run using the experiment data,
// including all necessary database writes and async task creation. Creating a run
// always happens within a transaction because they are caused by changes to database
// state (e.g. creating an experiment).
func (s *Server) createExperimentRun(ctx context.Context, tx txn.Txn, experiment *models.Experiment) (err error) {
	// Can we run this experiment?
	if !experiment.IsRunnable() {
		return nil
	}

	// Retrieve the model for the run
	var llm *models.LLM
	if llm, err = tx.GetModel(ctx, experiment.ModelID); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	llm.SetParameters(experiment.ModelParams)

	// Retrieve the prompt template for the run
	var template *models.PromptTemplate
	if template, err = tx.GetPromptTemplate(ctx, experiment.PromptTemplateID); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}

	// Retrieve all test cases for the task
	var page *models.TestCasePage
	if page, err = tx.ListTestCases(ctx, experiment.TaskID, nil); err != nil {
		return err
	}

	if len(page.TestCases) == 0 {
		return ErrNoTestCases
	}

	// Create the new run with the test cases
	run := &models.Run{
		ExperimentID: experiment.ID,
		Status:       enum.TaskStatusRunning,
	}
	run.SetTestCases(page.TestCases)

	if err = tx.CreateRun(ctx, run); err != nil {
		return err
	}

	// Queue the inference tasks for the run in the background
	if err = s.runInference(run.ID, llm, template, page.TestCases); err != nil {
		return err
	}

	experiment.Status = enum.ExperimentStatusActive
	if err = tx.UpdateExperiment(ctx, experiment); err != nil {
		return err
	}

	// Ensure that the run status is updated after all inference tasks are queued
	// TODO: This should be a callback with Radish rather than a polling task.
	s.tasks.Queue(radish.TaskFunc(func(ctx context.Context) (err error) {
		if err = s.updateRunStatus(ctx, run.ID); err != nil {
			log.Error().Err(err).Str("run_id", run.ID.String()).
				Msg("error updating run status")
			return err
		}

		// If we are still waiting for model results then retry the task
		if run.Status == enum.TaskStatusRunning {
			return errors.New("run is still active")
		}

		return nil
	}), radish.WithRetries(1024), radish.WithBackOff(radish.NewConstantBackOff(5*time.Second)))

	return nil
}

// This function does the retrieval part of generation and resolves any references to
// external documents in test cases by replacing the input values with the document
// content.
func (s *Server) resolveReferences(ctx context.Context, testCase *models.TestCase) (err error) {
	// Retrieve documents in a read-only transaction
	var tx txn.Txn
	if tx, err = s.documents.Begin(false); err != nil {
		return err
	}
	defer tx.Rollback()

	documents := make(map[ulid.ULID]*models.Document, 0)
	for _, v := range testCase.Inputs {
		if v.Type == enum.DataTypeDocument {
			var id ulid.ULID
			if id, err = ulid.Parse(v.Value); err != nil {
				return errors.New("could not parse document ID from test case input")
			}

			// Retrieve referenced documents
			var (
				doc *models.Document
				ok  bool
			)
			if doc, ok = documents[id]; !ok {
				if doc, err = tx.GetDocument(ctx, id); err != nil {
					if errors.Is(err, dberr.ErrNotFound) {
						return ErrNotFound
					}
					return err
				}
				documents[doc.ID] = doc
			}

			// Replace test case content with the document content
			v.Value = doc.Content
		}
	}
	return nil
}

// This function queues inference tasks for each test case.
func (s *Server) runInference(runID ulid.ULID, llm *models.LLM, template *models.PromptTemplate, testCases []*models.TestCase) (err error) {
	// Spawn inference tasks for each model result
	// Retry up to 3 times with exponential backoff
	for _, tc := range testCases {
		s.tasks.Queue(radish.TaskFunc(func(ctx context.Context) (err error) {
			gen := &models.Generation{
				ModelID:      llm.ID,
				ExperimentID: template.ExperimentID,
				RunID:        runID,
				TestCaseID:   tc.ID,
				Status:       enum.TaskStatusRunning,
				ModelParams:  llm.GetParameters(),
			}

			// Ensure there is a generation in the store
			if err = s.documents.CreateGeneration(ctx, gen); err != nil {
				log.Error().Err(err).Str("generation_id", gen.ID.String()).
					Msg("error creating generation in the database")
				return err
			}

			// Render the prompt for the test case
			if err = s.constructContext(ctx, gen, template, tc); err != nil {
				log.Error().Err(err).Str("test_case_id", tc.ID.String()).
					Msg("error rendering prompt for test case")
				gen.Status = enum.TaskStatusFailed
				gen.Error = err.Error()

				// Create the generation in the store with the error
				if err = s.documents.UpdateGeneration(ctx, gen); err != nil {
					log.Error().Err(err).Str("generation_id", gen.ID.String()).
						Msg("error creating failed generation in the database")
					return err
				}
			}

			// Perform inference for the test case
			if err = s.doInference(ctx, gen); err != nil {
				gen.Error = err.Error()
				switch {
				case utilerr.In(err, ai.ErrModelNotFound, ai.ErrBadRequest, ai.ErrUnauthorized, ai.ErrInsufficientBalance, ai.ErrNotSupported):
					// These errors require manual intervention so they should not be
					// retried automatically.
					log.Error().Err(err).Str("generation_id", gen.ID.String()).
						Msg("error performing inference")
				default:
					// Assume all other errors are transient and can be retried.
					// TODO: If retries are exceeded then tasks should be marked as
					// failed.
					log.Warn().Err(err).Str("generation_id", gen.ID.String()).
						Msg("error performing inference, retrying")
					return err
				}
			}

			// Create the generation in the store
			gen.Status = enum.TaskStatusCompleted
			if err = s.documents.UpdateGeneration(ctx, gen); err != nil {
				log.Error().Err(err).Str("generation_id", gen.ID.String()).
					Msg("error storing generation result in the database")
				return err
			}

			return nil
		}), radish.WithRetries(3), radish.WithBackOff(radish.NewExponentialBackOff(radish.WithInitialInterval(1*time.Minute))))
	}

	return nil
}

// Construct the context to prepare for inference.
func (s *Server) constructContext(ctx context.Context, gen *models.Generation, template *models.PromptTemplate, testCase *models.TestCase) (err error) {
	// Resolve any references in the test case inputs
	if err = s.resolveReferences(ctx, testCase); err != nil {
		return err
	}

	// Render the prompt template with the test case inputs
	if gen.RenderedPrompt, err = template.Render(testCase.Inputs); err != nil {
		return err
	}

	return nil
}

// Perform inference for a single model result and store the results on the model.
func (s *Server) doInference(ctx context.Context, result *models.Generation) (err error) {
	var llm *models.LLM
	if llm, err = result.Model(); err != nil {
		return err
	}

	// Do the inference and capture usage information
	var response *ai.ChatResponse
	if response, err = s.inference.ChatComplete(ctx, llm.Slug, result.RenderedPrompt.Messages(), true, result.ModelParams); err != nil {
		return err
	}

	if len(response.Choices) == 0 {
		return ai.ErrNoCompletions
	}

	log.Debug().Str("model_result_id", result.ID.String()).
		Str("model_slug", llm.Slug).
		Str("response_id", response.ID).
		Msg("inference completed successfully")

	// TODO: We can capture multiple generations here
	result.Output = response.Choices[0].Message.Content
	result.InputTokens = response.Usage.InputTokens
	result.OutputTokens = response.Usage.OutputTokens
	result.TotalTokens = response.Usage.TotalTokens
	result.InferenceStart = response.Usage.InferenceStart
	result.Latency = response.Usage.InferenceEnd.Sub(response.Usage.InferenceStart)
	result.APICost = response.Usage.APICost
	result.EnergyCost = response.Usage.EnergyCost
	return nil
}

// Update the status of a run based on the model results.
func (s *Server) updateRunStatus(ctx context.Context, id ulid.ULID) (err error) {
	// Get the latest version from the store
	var run *models.Run
	if run, err = s.store.GetRun(ctx, id); err != nil {
		return err
	}

	// Check the status of each model result and update the run status accordingly
	var numActive int

	if numActive == 0 {
		run.Status = enum.TaskStatusCompleted
	} else {
		run.Status = enum.TaskStatusRunning
	}
	return s.store.UpdateRun(ctx, run)
}

func (s *Server) GetRun(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
		run *models.Run
		out *api.Run
	)

	// Parse the run ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("run not found"))
		return
	}

	// Fetch the run from the store
	if run, err = s.store.GetRun(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("run not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve run"))
		return
	}

	// Convert the run to an API response
	if out, err = api.NewRun(run); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process run request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/runs/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) DeleteRun(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the run ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("run not found"))
		return
	}

	// Delete the run from the store
	if err = s.store.DeleteRun(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("run not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete run"))
		return
	}

	// If this is an HTMX request, trigger the run delete event
	if htmx.TriggerDeleteEvent(c, htmx.HTMXRun) {
		return
	}

	c.JSON(http.StatusNoContent, api.Reply{Success: true})
}
