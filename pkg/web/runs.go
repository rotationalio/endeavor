package web

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/enum"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/tasks/messages"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/rotationalio/endeavor/pkg/web/htmx"
	"github.com/rotationalio/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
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

	// Create the async tasks
	var run *models.Run
	if run, err = s.createRun(ctx, taskID, in); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("resource not found"))
		case errors.Is(err, ErrNoTestCases):
			c.JSON(http.StatusPreconditionFailed, api.Error("no test cases found for this task"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process create run request"))
		}
		return
	}

	// Create the run in the store
	if err = s.store.CreateRun(ctx, run); err != nil {
		if errors.Is(err, dberr.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("run already exists"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create run"))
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

	// Retrieve documents in a transaction
	var tx txn.Txn
	if tx, err = s.documents.Begin(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	documents := make(map[ulid.ULID]*models.Document, 0)
	for _, testCase := range testCases {
		for _, v := range testCase.Inputs {
			if v.Type == enum.DataTypeDocument {
				var id ulid.ULID
				if id, err = ulid.Parse(v.Value); err != nil {
					return nil, errors.New("could not parse document ID from test case input")
				}

				// Retrieve referenced documents, should this be a transaction?
				var (
					doc *models.Document
					ok  bool
				)
				if doc, ok = documents[id]; !ok {
					if doc, err = tx.GetDocument(ctx, id); err != nil {
						if errors.Is(err, dberr.ErrNotFound) {
							return nil, ErrNotFound
						}
						return nil, err
					}
					documents[doc.ID] = doc
				}

				// Replace test case content with the document content
				v.Value = doc.Content
			}
		}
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

	// Now that all the prompts are rendered we can spawn all the async tasks
	// TODO: This can be done in a goroutine with proper error handling
	for _, result := range results {
		var llm *models.Model
		if llm, err = result.Model(); err != nil {
			return nil, err
		}

		// Spawn the async task
		message := &messages.GenerateTextMessage{
			Provider:        llm.Provider,
			Model:           llm.Name,
			ModelParameters: result.ModelParams,
			Messages:        result.RenderedPrompt,
		}
		if llm.Endpoint.Valid {
			message.ProviderURL = llm.Endpoint.String
		}
		if result.AsyncTaskID, err = s.tasks.DelayKwargs(message); err != nil {
			return nil, err
		}
	}

	// Create the run to store in the database
	run = &models.Run{
		TaskID: taskID,
		Status: enum.TaskStatusRunning,
	}
	run.SetResults(results)
	return run, nil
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
