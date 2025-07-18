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

func (s *Server) CreateRun(c *gin.Context) {
	var (
		err    error
		in     *api.CreateRunRequest
		out    *api.Run
		taskID ulid.ULID
	)

	ctx := c.Request.Context()

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Bind the request body to the request struct
	in = &api.CreateRunRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse create run request"))
		return
	}

	// Validate the create run request
	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error("invalid create run request"))
		return
	}

	// Create the run and all dependencies in the store
	var run *models.Run
	if run, err = s.createRun(ctx, taskID, in); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("resource not found"))
		case errors.Is(err, ErrNoTestCases):
			c.JSON(http.StatusPreconditionFailed, api.Error("no test cases found for this task"))
		case errors.Is(err, dberr.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("run already exists"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process create run request"))
		}
		return
	}

	// If this is an HTMX request, trigger the run update event
	if htmx.TriggerCreateEvent(c, htmx.HTMXRun) {
		return
	}

	// Convert the run to an API response
	if out, err = api.NewRun(run); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process run request"))
		return
	}

	c.JSON(http.StatusCreated, out)
}

// This function handles the process of creating a run, including any necessary
// database lookups or async tasks that need to be started. This assumes that the
// request is already validated.
func (s *Server) createRun(ctx context.Context, taskID ulid.ULID, in *api.CreateRunRequest) (run *models.Run, err error) {
	var (
		llms      []*models.Model
		templates []*models.PromptTemplate
		testCases []*models.TestCase
		results   []*models.ModelResult
	)

	// Retrieve the models and prompt templates required for the run
	if llms, templates, testCases, err = s.store.GetRunArtifacts(ctx, taskID, in.ModelIDs, in.PromptTemplateIDs); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if len(testCases) == 0 {
		return nil, ErrNoTestCases
	}

	// Do the retrieval part of RAG. This function will directly replace any referenced
	// values in test cases with the actual content.
	if err = s.resolveReferences(ctx, testCases); err != nil {
		return nil, err
	}

	type ClassParams struct {
		m int
		t int
		p int
	}

	// Create all model results for the run
	numCombinations := len(llms) * len(templates) * len(in.ModelParameters) * len(testCases)
	classes := make(map[ClassParams]ulid.ULID, 0)
	results = make([]*models.ModelResult, 0, numCombinations)
	for m, model := range llms {
		for t, template := range templates {
			for p, params := range in.ModelParameters {
				// Determine the class ID for this combination
				var (
					classID ulid.ULID
					ok      bool
				)
				key := ClassParams{m, t, p}
				if classID, ok = classes[key]; !ok {
					classID = ulid.Make()
					classes[key] = classID
				}

				// Add the test cases for this class
				for _, testCase := range testCases {
					// Attempt to render the prompt template with the test case
					result := &models.ModelResult{
						ClassID:     classID,
						ModelParams: params,
						Status:      enum.TaskStatusRunning,
					}
					if result.RenderedPrompt, err = template.Render(testCase.Inputs); err != nil {
						return nil, err
					}
					result.SetModel(model)
					result.SetPromptTemplate(template)
					result.SetTestCase(testCase)
					results = append(results, result)
				}
			}
		}
	}

	// Now that all the prompts are rendered, create the run with the model results.
	run = &models.Run{
		TaskID: taskID,
		Status: enum.TaskStatusRunning,
	}
	run.SetResults(results)
	if err = s.store.CreateRun(ctx, run); err != nil {
		return nil, err
	}

	// Queue the inference tasks for the run in the background
	if err = s.runInference(results); err != nil {
		return nil, err
	}

	// Ensure that the run status is updated after all inference tasks are queued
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

	return run, nil
}

// This function does the retrieval part of generation and resolves any references to
// external documents in test cases by replacing the input values with the document
// content.
func (s *Server) resolveReferences(ctx context.Context, testCases []*models.TestCase) (err error) {
	// Retrieve documents in a read-only transaction
	var tx txn.Txn
	if tx, err = s.documents.Begin(false); err != nil {
		return err
	}
	defer tx.Rollback()

	documents := make(map[ulid.ULID]*models.Document, 0)
	for _, testCase := range testCases {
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
	}
	return nil
}

// This function queues the inference tasks for each model result in the run. This
// should be done in a goroutine so that it does not block API requests.
func (s *Server) runInference(results []*models.ModelResult) (err error) {
	// Spawn inference tasks for each model result
	// Retry up to 3 times with exponential backoff
	for _, result := range results {
		s.tasks.Queue(radish.TaskFunc(func(ctx context.Context) (err error) {
			if err = s.doInference(ctx, result); err != nil {
				result.Error = models.NullString(err.Error())
				switch {
				case utilerr.In(err, ai.ErrModelNotFound, ai.ErrBadRequest, ai.ErrUnauthorized, ai.ErrInsufficientBalance, ai.ErrNotSupported):
					// These errors require manual intervention so they should not be
					// retried automatically.
					log.Error().Err(err).Str("model_result_id", result.ID.String()).
						Msg("error performing inference")
					result.Status = enum.TaskStatusFailed
				default:
					// Assume all other errors are transient and can be retried.
					// TODO: If retries are exceeded then tasks should be marked as
					// failed.
					log.Warn().Err(err).Str("model_result_id", result.ID.String()).
						Msg("error performing inference, retrying")
					return err
				}
			} else {
				result.Status = enum.TaskStatusCompleted
			}

			// Update the model result in the store
			if err = s.store.UpdateModelResult(ctx, result); err != nil {
				log.Error().Err(err).Str("model_result_id", result.ID.String()).
					Msg("error updating model result after inference")
				return err
			}

			return nil
		}), radish.WithRetries(3), radish.WithBackOff(radish.NewExponentialBackOff(radish.WithInitialInterval(1*time.Minute))))
	}

	return nil
}

// Perform inference for a single model result and store the results on the model.
func (s *Server) doInference(ctx context.Context, result *models.ModelResult) (err error) {
	var llm *models.Model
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
	result.Output = models.NullString(response.Choices[0].Message.Content)
	result.InputTokens = models.NullInt64(response.Usage.InputTokens)
	result.OutputTokens = models.NullInt64(response.Usage.OutputTokens)
	result.TotalTokens = models.NullInt64(response.Usage.TotalTokens)
	result.InferenceStart = models.NullTime(response.Usage.InferenceStart)
	result.InferenceEnd = models.NullTime(response.Usage.InferenceEnd)
	result.APICost = models.NullFloat64(response.Usage.APICost)
	result.EnergyCost = models.NullFloat64(response.Usage.EnergyCost)
	return nil
}

// Update the status of a run based on the model results.
func (s *Server) updateRunStatus(ctx context.Context, id ulid.ULID) (err error) {
	// Get the latest version from the store
	var run *models.Run
	if run, err = s.store.GetRun(ctx, id); err != nil {
		return err
	}

	var results []*models.ModelResult
	if results, err = run.Results(); err != nil {
		return err
	}

	// Check the status of each model result and update the run status accordingly
	var numActive int
	for _, result := range results {
		if result.Status == enum.TaskStatusRunning {
			numActive++
		}
	}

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
