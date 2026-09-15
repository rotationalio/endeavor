package server

// JSON-only APIv2 generation routes and handlers.

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation Handlers
//=============================================================================

// ListGenerations returns a paginated list of generations.
func (s *Server) ListGenerations(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		in          *api.GenerationListQuery
		generations []*models.Generation
		out         *api.GenerationList
	)

	in = &api.GenerationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse generation list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate generation list query")
	}

	if generations, err = s.store.ListGenerations(ctx, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	out = api.NewGenerationList(generations, in)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// RetrieveGeneration returns a single generation by ID.
func (s *Server) RetrieveGeneration(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         ulid.ULID
		generation *models.Generation
		prev       *models.Generation
		next       *models.Generation
		out        *api.Generation
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		if generation, err = tx.RetrieveGeneration(id); err != nil {
			return err
		}

		if prev, next, err = tx.RetrievePrevNextGenerations(generation); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	out = api.NewGeneration(generation)
	if prev != nil {
		out.PrevID = prev.ID
	}
	if next != nil {
		out.NextID = next.ID
	}

	// Add attachments to the generation
	out.InputAttachments = api.NewAttachments(generation.InputAttachments, s.URL())
	out.OutputAttachments = api.NewAttachments(generation.OutputAttachments, s.URL())

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

const generationDeleteTemplate = "components/modals/delete.html"

// DeleteGenerationModal renders the shared delete confirmation for a generation.
func (s *Server) DeleteGenerationModal(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         ulid.ULID
		generation *models.Generation
		out        *api.Generation
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if generation, err = s.store.RetrieveGeneration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	out = api.NewGeneration(generation)
	name := out.Title
	if name == "" {
		name = out.ID.String()
	}
	c.HTML(http.StatusOK, generationDeleteTemplate, scene.New(c).WithResource(resource.Generation, name, out.URL(true)).WithAPIData(out))
	return nil
}

// DeleteGeneration deletes a generation by ID.
func (s *Server) DeleteGeneration(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteGeneration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	if htmx.TriggerDeleteEvent(c, resource.Generation) {
		return nil
	}

	c.Status(http.StatusNoContent)
	return nil
}

// TestCaseFromGenerationModal renders the modal for creating a new test case from a generation.
func (s *Server) TestCaseFromGenerationModal(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         ulid.ULID
		generation *models.Generation
		experiment *models.Experiment
		task       *models.Task
		tasks      []*models.Task
		versions   []*models.TestCaseVersion
		usedTasks  map[ulid.ULID]struct{}
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		if generation, err = tx.RetrieveGeneration(id); err != nil {
			return err
		}
		if !generation.ExperimentID.Valid || generation.ExperimentID.ULID.IsZero() {
			return api.Error(http.StatusBadRequest, errors.New("test cases can only be created from experiment generations"), "test cases can only be created from experiment generations")
		}
		if experiment, err = tx.RetrieveExperiment(generation.ExperimentID.ULID); err != nil {
			return err
		}
		if task, err = tx.RetrieveTask(experiment.TaskID); err != nil {
			return err
		}

		// A task may only receive one test case for a generation. Find any
		// tasks that already have a test case version for this generation and
		// omit them from the task selector.
		var cursor tidal.Cursor[*models.TestCaseVersion]
		if cursor, err = tx.ListTestCaseVersions(filter.Where("generation_id", filter.Eq, id)); err != nil {
			return err
		}
		if versions, err = cursor.List(); err != nil {
			cursor.CloseRows()
			return err
		}
		cursor.CloseRows()

		usedTasks = make(map[ulid.ULID]struct{})
		for _, version := range versions {
			var taskCaseCursor tidal.Cursor[*models.TaskTestCase]
			if taskCaseCursor, err = tx.ListTaskTestCases(filter.Where("test_case_id", filter.Eq, version.TestCaseID)); err != nil {
				return err
			}
			var taskCases []*models.TaskTestCase
			if taskCases, err = taskCaseCursor.List(); err != nil {
				taskCaseCursor.CloseRows()
				return err
			}
			taskCaseCursor.CloseRows()
			for _, taskCase := range taskCases {
				usedTasks[taskCase.TaskID] = struct{}{}
			}
		}

		tasks, err = tx.MaterializeTasks(filter.OrderBy("name").And("agent_id", filter.Eq, task.AgentID))
		if err != nil {
			return err
		}
		tasks = slices.DeleteFunc(tasks, func(task *models.Task) bool {
			_, used := usedTasks[task.ID]
			return used
		})
		return err
	}); err != nil {
		if herr, ok := err.(*errors.HTTPError); ok {
			return herr
		}
		return s.ReplyStoreError(err, resource.Generation)
	}

	name := generation.Title.String
	if name == "" {
		name = generation.ID.String()
	}

	data := struct {
		ID    ulid.ULID
		Name  string
		Tasks []*api.Task
	}{
		ID:    generation.ID,
		Name:  name,
		Tasks: make([]*api.Task, 0, len(tasks)),
	}
	for _, task := range tasks {
		data.Tasks = append(data.Tasks, api.NewTask(task))
	}

	c.HTML(http.StatusOK, "studio/generations/partials/testcase.html", data)
	return nil
}

// TestCaseFromGeneration creates a new test case from a generation.
func (s *Server) TestCaseFromGeneration(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		id       ulid.ULID
		in       *api.TestCaseConvertRequest
		testCase *models.TestCase
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.TestCaseConvertRequest{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse test case convert request")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate test case convert request")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		var (
			generation *models.Generation
			tc         *models.TestCase
			tv         *models.TestCaseVersion
			form       *api.TestCaseForm
		)

		if generation, err = tx.RetrieveGeneration(id); err != nil {
			return err
		}

		// Input cannot be used for experiment generations because the test case
		// already exists.
		if generation.ExperimentID.Valid && in.FromInput {
			return api.Error(http.StatusBadRequest, errors.New("from_input is not allowed for experiment generations"), "from_input is not allowed for experiment generations")
		}

		// Prevent duplicate submissions to this task when the modal was opened
		// before another request submitted this generation.
		var versions []*models.TestCaseVersion
		var cursor tidal.Cursor[*models.TestCaseVersion]
		if cursor, err = tx.ListTestCaseVersions(filter.Where("generation_id", filter.Eq, id)); err != nil {
			return err
		}
		if versions, err = cursor.List(); err != nil {
			cursor.CloseRows()
			return err
		}
		cursor.CloseRows()
		for _, version := range versions {
			var taskCaseCursor tidal.Cursor[*models.TaskTestCase]
			if taskCaseCursor, err = tx.ListTaskTestCases(filter.
				Where("task_id", filter.Eq, in.TaskID).
				And("test_case_id", filter.Eq, version.TestCaseID)); err != nil {
				return err
			}
			var taskCases []*models.TaskTestCase
			if taskCases, err = taskCaseCursor.List(); err != nil {
				taskCaseCursor.CloseRows()
				return err
			}
			taskCaseCursor.CloseRows()
			if len(taskCases) > 0 {
				return api.Error(http.StatusConflict, errors.New("generation has already been submitted as a test case for this task"), "generation has already been submitted as a test case for this task")
			}
		}

		// Create the test case from the generation
		// TODO: Add attachments for the input case.
		form = api.NewTestCaseForm(generation, in.FromInput)
		if in.Name != "" {
			form.Title = in.Name
		}

		if tc, tv, err = form.Models(); err != nil {
			return err
		}
		tv.GenerationID = ulid.NullULID{ULID: generation.ID, Valid: !generation.ID.IsZero()}

		// For generated test cases, store the prompt and model info
		tc.Prompt = fields.NullJSONB(generation.Prompt)
		tc.GeneratedBy = fields.NullJSONB(generation.Model)

		if _, err = tx.CreateTestCase(tc); err != nil {
			return err
		}

		tv.TestCaseID = tc.ID
		if _, err = tx.CreateTestCaseVersion(tv); err != nil {
			return err
		}

		for _, attachment := range form.Attachments {
			if _, err = tx.CreateTestCaseAttachment(&models.TestCaseAttachment{
				TestCaseVersionID: tv.ID,
				MediaID:           attachment,
			}); err != nil {
				return err
			}
		}

		if _, err = tx.CreateTaskTestCase(&models.TaskTestCase{
			TaskID:     in.TaskID,
			TestCaseID: tc.ID,
		}); err != nil {
			return err
		}

		// Retrieve the test case to return to the frontend.
		if testCase, err = tx.RetrieveTestCase(tc.ID); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return s.ReplyHTTPError(err, resource.Generation)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.TestCase)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewTestCase(testCase))
	return nil
}

// SetGoldenExamples sets the golden examples for the given test cases to the
// generation in the URL.
func (s *Server) SetGoldenExamples(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		in  *api.SetGoldenExamplesRequest
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.SetGoldenExamplesRequest{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse set golden examples request")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate set golden examples request")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		// Materialize the set of test case IDs with this generation.
		var cursor tidal.Cursor[*models.TestCase]
		if cursor, err = tx.ListTestCases(filter.Where("golden_example", filter.Eq, id)); err != nil {
			return err
		}

		exists := make(map[ulid.ULID]*models.TestCase)
		for cursor.Next() {
			var tc *models.TestCase
			if tc, err = cursor.Model(); err != nil {
				return err
			}
			exists[tc.ID] = tc
		}

		if err = cursor.Err(); err != nil {
			return err
		}

		// Add golden examples not in the set
		for _, testCaseID := range in.TestCaseIDs {
			if _, ok := exists[testCaseID]; !ok {
				var tc *models.TestCase
				if tc, err = tx.RetrieveTestCase(testCaseID); err != nil {
					return err
				}

				tc.GoldenExample = ulid.NullULID{ULID: id, Valid: true}
				if err = tx.UpdateTestCase(tc); err != nil {
					return err
				}
			}
		}

		// Remove golden examples not in the request
		for testCaseID, tc := range exists {
			if !slices.Contains(in.TestCaseIDs, testCaseID) {
				tc.GoldenExample = ulid.NullULID{}
				if err = tx.UpdateTestCase(tc); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Generation)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.TestCase)
		return nil
	}

	c.Status(http.StatusNoContent)
	return nil
}

//=============================================================================
// Generation Media Handlers
//=============================================================================

// TODO: generation media endpoints are intentionally deferred.
// Implement after v2 media endpoints land, using parent-relation helpers
// (same pattern as provider/models) to avoid duplicated list/retrieve wiring.

//=============================================================================
// Generation Comment Handlers
//=============================================================================

// ListGenerationComments returns a paginated list of comments for a generation.
func (s *Server) ListGenerationComments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return s.listComments(func(ctx context.Context, c *gin.Context) (objectID ulid.ULID, objectType enum.ContentType, herr *errors.HTTPError) {
		if objectID, herr = ParseULID(c, "id"); herr != nil {
			return
		}
		return objectID, enum.ContentTypeGeneration, nil
	})(ctx, c)
}

// CreateGenerationComment creates a new comment for a generation.
func (s *Server) CreateGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return s.createComment(func(ctx context.Context, c *gin.Context) (objectID ulid.ULID, objectType enum.ContentType, herr *errors.HTTPError) {
		if objectID, herr = ParseULID(c, "id"); herr != nil {
			return
		}
		return objectID, enum.ContentTypeGeneration, nil
	})(ctx, c)
}

func (s *Server) UpdateGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var id ulid.ULID
	if id, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	return s.updateComment(id)(ctx, c)
}

// DeleteGenerationComment deletes a comment for a generation.
func (s *Server) DeleteGenerationComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var id ulid.ULID
	if id, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	return s.deleteComment(id)(ctx, c)
}
