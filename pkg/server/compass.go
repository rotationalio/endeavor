package server

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	generateDomainTemplate  = "workspace/compass/partials/domain.html"
	deleteContextTemplate   = "workspace/compass/partials/delete_context.html"
	previewAgentTemplate    = "workspace/compass/partials/preview_agent.html"
	tasksAndMetricsTemplate = "workspace/compass/partials/tasks_and_metrics.html"
	deleteTaskTemplate      = "workspace/compass/partials/delete_task.html"
	deleteMetricTemplate    = "workspace/compass/partials/delete_metric.html"
	testCasesTemplate       = "workspace/compass/partials/test_cases.html"
	testCasesListTemplate   = "workspace/compass/partials/test_cases_list.html"
	experimentTemplate      = "workspace/compass/partials/experiment.html"
	deleteTestCaseTemplate  = "workspace/compass/partials/delete_test_case.html"
	experimentListTemplate  = "workspace/compass/partials/experiment_list.html"
	modelOptionsTemplate    = "workspace/compass/partials/model_options.html"
)

func (s *Server) GenerateDomain(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			in  *compass.GenerateDomainRequest
			out *compass.GenerateDomainResponse
			err error
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if err = c.BindJSON(&in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse generate domain request")
		}

		if err = in.Validate(); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "invalid generate domain request")
		}

		if out, err = s.compass.GenerateDomain(compassRequestContext(c), in); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not generate domain")
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) DeleteContext(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(nil),
		})

		return nil
	}
}

func (s *Server) GenerateAgentPreview(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			in  *compass.GenerateAgentPreviewRequest
			out *compass.GenerateAgentPreviewResponse
			err error
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if err = c.BindJSON(&in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse preview agent request")
		}

		if err = in.Validate(); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "invalid preview agent request")
		}

		if out, err = s.compass.GenerateAgentPreview(compassRequestContext(c), in); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not generate agent preview")
		}

		// Pass the name and description to be included in the response.
		// This is needed because the preview step is rendered before the agent is created.
		if out.Name == "" {
			out.Name = in.Name
		}

		if out.Description == "" {
			out.Description = in.Description
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) GenerateTasksAndMetrics(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			in  *compass.GenerateTasksAndMetricsRequest
			out *compass.GenerateTasksAndMetricsResponse
			err error
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if err = c.BindJSON(&in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse generate tasks and metrics request")
		}

		if out, err = s.compass.GenerateTasksAndMetrics(compassRequestContext(c), in); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not generate tasks and metrics")
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) DeleteCompassAgentTask(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err  error
			pane int
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
			return api.Error(http.StatusBadRequest, err, "pane must be a valid integer")
		}

		out := &compass.DeleteTaskResponse{
			Pane: pane,
		}

		c.Header(htmx.HXTriggerAfterSettle, "compass-task-deleted")
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) DeleteCompassAgentMetric(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err    error
			pane   int
			metric int
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
			return api.Error(http.StatusBadRequest, err, "pane must be a valid integer")
		}

		if metric, err = strconv.Atoi(c.Query("metric")); err != nil {
			return api.Error(http.StatusBadRequest, err, "metric must be a valid integer")
		}

		out := &compass.DeleteMetricResponse{
			Pane:   pane,
			Metric: metric,
		}

		c.Header(htmx.HXTriggerAfterSettle, "compass-metric-deleted")
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

// CreateCompassAgentTasks creates multiple tasks and their associated metrics for an
// agent in one request for the Compass workflow.
func (s *Server) CreateCompassAgentTasks(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			in      *compass.TasksAndMetrics
			err     error
			agentID ulid.ULID
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if agentID, err = ulid.Parse(c.Param("id")); err != nil {
			return api.Error(http.StatusNotFound, err, "agent not found")
		}

		if err = c.BindJSON(&in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse create compass agent tasks request")
		}

		if len(in.Tasks) == 0 {
			return api.Error(http.StatusBadRequest, errors.New("tasks must not be empty"), "tasks must not be empty")
		}

		// Deduplicate by normalized task name so only one row is created per title.
		seen := make(map[string]struct{}, len(in.Tasks))
		deduped := make([]*api.Task, 0, len(in.Tasks))
		for _, t := range in.Tasks {
			if t == nil {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(t.Name))
			if key == "" {
				continue
			}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			deduped = append(deduped, t)
		}

		if len(deduped) == 0 {
			return api.Error(http.StatusBadRequest, errors.New("tasks must not be empty"), "tasks must not be empty")
		}

		prepared := make([]*models.Task, 0, len(deduped))
		for _, taskIn := range deduped {
			var task *models.Task

			if err = taskIn.Validate(http.MethodPost); err != nil {
				return api.Error(http.StatusUnprocessableEntity, err, "invalid task")
			}

			if task, err = taskIn.Model(); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not convert task data")
			}
			task.AgentID = agentID
			// TODO: removed flask computed metrics here; add them back if necessary
			// or remove this TODO when compass is updated for the endeavor horizon
			// runner.
			prepared = append(prepared, task)
		}

		var createdTasks []*models.Task
		if createdTasks, err = s.store.CreateCompassAgentTasks(ctx, prepared); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}
		telemetry.IncrTasksCounter(ctx, telemetry.UserAttributes(c)...)

		if len(createdTasks) != len(deduped) {
			return api.Error(http.StatusInternalServerError, errors.New("could not process created tasks"), "could not process created tasks")
		}
		out := make([]*api.Task, 0, len(createdTasks))
		for i, task := range createdTasks {
			apiTask := api.NewTask(task)
			// Metrics from the save request (same order as deduped / createdTasks); avoids an extra read.
			apiTask.Metrics = cloneMetricPtrs(deduped[i].Metrics)
			out = append(out, apiTask)
		}

		response := &compass.CompassTasksAndMetricsResponse{
			Tasks: out,
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     response,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(response),
		})

		return nil
	}
}

// GenerateTestCases returns an HTML fragment for test cases generated for a task.
func (s *Server) GenerateTestCases(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			in   *compass.GenerateTestCasesRequest
			out  *compass.GenerateTestCasesResponse
			err  error
			pane int
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if err = c.BindJSON(&in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse generate test cases request")
		}

		if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
			return api.Error(http.StatusBadRequest, err, "pane must be a valid integer")
		}

		if out, err = s.compass.GenerateTestCases(compassRequestContext(c), in); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not generate test cases")
		}
		out.Pane = pane

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) CreateCompassTestCases(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			in      *compass.CreateCompassTestCasesRequest
			err     error
			agentID ulid.ULID
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		// Get the agent ID from the session.
		session := scene.GetSession(c)
		if session == nil || session.AgentID == nil {
			return api.Error(http.StatusBadRequest, errors.New("agent not found"), "agent not found")
		}
		agentID = *session.AgentID

		if err = c.BindJSON(&in); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not parse create compass test cases request")
		}

		if len(in.TestCasesGroups) == 0 {
			return api.Error(http.StatusBadRequest, errors.New("test cases must not be empty"), "test cases must not be empty")
		}

		seenTask := make(map[ulid.ULID]struct{}, len(in.TestCasesGroups))
		preparedCap := 0
		for _, g := range in.TestCasesGroups {
			if err = in.ValidateGroup(g, seenTask); err != nil {
				return api.Error(http.StatusUnprocessableEntity, err, "invalid test cases group")
			}

			seenTask[g.TaskID] = struct{}{}
			preparedCap += len(g.TestCases)
		}

		distinctTasks := make([]*models.Task, 0, len(in.TestCasesGroups))

		// Create test cases in the database
		if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
			for _, g := range in.TestCasesGroups {
				var dbTask *models.Task
				if dbTask, err = tx.RetrieveTask(g.TaskID); err != nil {
					return err
				}

				// Verify the task belongs to the agent.
				if dbTask.AgentID != agentID {
					return errors.New("task does not belong to agent")
				}
				distinctTasks = append(distinctTasks, dbTask)

				for _, tc := range g.TestCases {
					// Build the test case form from the request data.
					form := tc.TestCaseForm()
					if err = form.Validate(http.MethodPost); err != nil {
						return api.Error(http.StatusUnprocessableEntity, err, "invalid test case")
					}

					var tv *models.TestCaseVersion
					var tc *models.TestCase
					if tc, tv, err = form.Models(); err != nil {
						return api.Error(http.StatusInternalServerError, err, "could not convert test case data")
					}

					if err = tx.CreateCompassTestCase(g.TaskID, tc, tv); err != nil {
						return err
					}
				}
			}
			return nil
		}); err != nil {
			switch e := err.(type) {
			case *errors.HTTPError:
				return e
			default:
				return s.ReplyStoreError(err, resource.TestCase)
			}
		}

		// Build the task list for the experiments partial. Metrics are loaded per task so
		// the experiment generation request can include them via the compass-task1 hidden fields.
		// TODO: Return the metrics for the task once the v2 metrics models are implemented.
		apiTasks := make([]*api.Task, 0, len(distinctTasks))
		for _, dbTask := range distinctTasks {
			apiTasks = append(apiTasks, api.NewTask(dbTask))
		}

		response := &compass.CompassTestCasesResponse{
			Tasks: apiTasks,
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     response,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(response),
		})

		return nil
	}
}

func (s *Server) DeleteCompassTestCases(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err  error
			pane int
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
			return api.Error(http.StatusBadRequest, err, "pane must be a valid integer")
		}

		out := &compass.DeleteResponse{
			Pane: pane,
		}

		c.Header(htmx.HXTriggerAfterSettle, "compass-test-case-deleted")

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

// GenerateExperiments returns an HTML fragment for experiments generated for a task.
func (s *Server) GenerateExperiments(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			in     *compass.GenerateExperimentsRequest
			err    error
			pane   int
			taskID ulid.ULID
			models []*models.Model
			out    *compass.GenerateExperimentsResponse
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		if err = c.BindJSON(&in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse generate experiments request")
		}

		// Get the names of models saved in the registry.
		if models, err = s.store.ListModels(ctx, filter.New()); err != nil {
			return s.ReplyStoreError(err, resource.Model)
		}

		in.LLMs = make([]string, 0, len(models))
		for _, model := range models {
			in.LLMs = append(in.LLMs, model.Slug)
		}

		// Get the pane from the query parameters. The pane is the index of the active experiment tab.
		// This is used to display the correct experiment results in the UI.
		if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
			return api.Error(http.StatusBadRequest, err, "pane must be a valid integer")
		}
		if taskID, err = ulid.Parse(c.Query("task_id")); err != nil {
			return api.Error(http.StatusBadRequest, err, "task_id must be a valid ULID")
		}

		if out, err = s.compass.GenerateExperiments(compassRequestContext(c), in); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not generate experiments")
		}
		if out.TokenCount, err = s.countCompassExperimentPromptTokens(ctx, taskID, out.SystemPrompt, out.UserPrompt); err != nil {
			return s.ReplyStoreError(err, resource.TestCase)
		}

		out.TaskID = taskID
		out.Pane = pane

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

// EstimateCompassExperimentTokens calculates the input-token estimate for the
// current, unsaved Compass experiment prompts and the task's saved test cases.
func (s *Server) EstimateCompassExperimentTokens(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	if !htmx.IsHTMXRequest(c) {
		return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
	}

	in := &compass.EstimateExperimentTokensRequest{}
	if err := c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse Compass experiment token count request")
	}
	if in.TaskID.IsZero() {
		return api.Error(http.StatusBadRequest, errors.ErrNotFound, "task_id is required")
	}

	versions, err := s.compassTaskTestCaseVersions(ctx, in.TaskID)
	if err != nil {
		return s.ReplyStoreError(err, resource.TestCase)
	}

	prompts := templates.Templates{
		{Index: 0, Role: prompts.RoleSystem, Content: in.SystemPrompt, Renderer: render.Go},
		{Index: 1, Role: prompts.RoleUser, Content: in.UserPrompt, Renderer: render.Go},
	}

	tokenCountResult := &api.TokenCountResult{}

	tokenCount, err := countExperimentPromptTokens(prompts, versions)
	tokenCountResult.Count = tokenCount
	if err != nil {
		tokenCountResult.Error = err.Error()
	}

	c.HTML(http.StatusOK, "studio/experiments/partials/tokens.html", scene.New(c).WithAPIData(tokenCountResult))
	return nil
}

// countCompassExperimentPromptTokens estimates the input tokens for a generated
// Compass experiment against the task's current test case versions.
func (s *Server) countCompassExperimentPromptTokens(ctx context.Context, taskID ulid.ULID, systemPrompt, userPrompt string) (count int, err error) {
	var versions []*models.TestCaseVersion
	if versions, err = s.compassTaskTestCaseVersions(ctx, taskID); err != nil {
		return 0, err
	}

	prompts := templates.Templates{
		{Index: 0, Role: prompts.RoleSystem, Content: systemPrompt, Renderer: render.Go},
		{Index: 1, Role: prompts.RoleUser, Content: userPrompt, Renderer: render.Go},
	}
	return countExperimentPromptTokens(prompts, versions)
}

// compassTaskTestCaseVersions returns the current versions of a task's test
// cases for Compass experiment token estimation.
func (s *Server) compassTaskTestCaseVersions(ctx context.Context, taskID ulid.ULID) (versions []*models.TestCaseVersion, err error) {
	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		var cursor tidal.Cursor[*models.TaskTestCase]
		if cursor, err = tx.ListTaskTestCases(filter.Where("task_id", filter.Eq, taskID)); err != nil {
			return err
		}
		defer cursor.CloseRows()

		var associations []*models.TaskTestCase
		if associations, err = cursor.List(); err != nil {
			return err
		}

		versions = make([]*models.TestCaseVersion, 0, len(associations))
		for _, association := range associations {
			var testCase *models.TestCase
			if testCase, err = tx.RetrieveTestCase(association.TestCaseID); err != nil {
				return err
			}
			if testCase.Latest == nil {
				continue
			}

			var version *models.TestCaseVersion
			if version, err = tx.RetrieveTestCaseVersion(testCase.Latest.ID); err != nil {
				return err
			}
			versions = append(versions, version)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return versions, nil
}

func (s *Server) CreateCompassExperiments(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		in      *compass.CreateCompassExperimentsRequest
		err     error
		agentID ulid.ULID
		userID  ulid.ULID
	)

	if !htmx.IsHTMXRequest(c) {
		return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
	}
	if authenticatedUserID, herr := userFromClaims(c); herr != nil {
		return herr
	} else {
		userID = authenticatedUserID
	}

	// Get agent ID from the session.
	session := scene.GetSession(c)
	if session == nil || session.AgentID == nil {
		return api.Error(http.StatusBadRequest, errors.New("agent not found"), "agent not found")
	}
	agentID = *session.AgentID

	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse create compass experiments request")
	}

	if len(in.ExperimentsGroups) == 0 {
		return api.Error(http.StatusBadRequest, errors.New("experiments must not be empty"), "experiments must not be empty")
	}

	seenTask := make(map[ulid.ULID]struct{}, len(in.ExperimentsGroups))
	preparedCap := 0
	for _, g := range in.ExperimentsGroups {
		if g == nil {
			continue
		}
		seenTask[g.TaskID] = struct{}{}
		preparedCap += len(g.Experiments)
	}

	prepared := make([]*models.Experiment, 0, preparedCap)
	for _, g := range in.ExperimentsGroups {
		var dbTask *models.Task
		if dbTask, err = s.store.RetrieveTask(ctx, g.TaskID); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		// Verify the task belongs to the agent.
		if dbTask.AgentID != agentID {
			return api.Error(http.StatusNotFound, errors.New("task not found"), "task not found")
		}

		for _, e := range g.Experiments {
			if err = e.Validate(c.Request.Method); err != nil {
				return api.Error(http.StatusUnprocessableEntity, err, "invalid experiment")
			}

			var experiment *models.Experiment
			if experiment, err = e.Model(); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not convert experiment data")
			}

			experiment.TaskID = g.TaskID
			prepared = append(prepared, experiment)
		}
	}

	// Create each experiment with the task's current test case versions, then
	// verify it is runnable before scheduling its generation tasks.
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (terr error) {
		testCaseVersionIDs := make(map[ulid.ULID][]ulid.ULID, len(seenTask))
		for taskID := range seenTask {
			var cursor tidal.Cursor[*models.TaskTestCase]
			if cursor, terr = tx.ListTaskTestCases(filter.Where("task_id", filter.Eq, taskID)); terr != nil {
				return terr
			}

			var associations []*models.TaskTestCase
			if associations, terr = cursor.List(); terr != nil {
				_ = cursor.CloseRows()
				return terr
			}
			if terr = cursor.CloseRows(); terr != nil {
				return terr
			}

			for _, association := range associations {
				var testCase *models.TestCase
				if testCase, terr = tx.RetrieveTestCase(association.TestCaseID); terr != nil {
					return terr
				}
				if testCase.Latest != nil {
					testCaseVersionIDs[taskID] = append(testCaseVersionIDs[taskID], testCase.Latest.ID)
				}
			}
		}

		for _, experiment := range prepared {
			if _, terr = tx.CreateExperiment(experiment); terr != nil {
				return terr
			}
			if _, terr = tx.CreateReview(&models.Review{
				ExperimentID: experiment.ID,
				UserID:       userID,
				Status:       enum.ReviewStatusInvited,
			}); terr != nil {
				return terr
			}

			for _, testCaseVersionID := range testCaseVersionIDs[experiment.TaskID] {
				if _, terr = tx.CreateExperimentTestCase(&models.ExperimentTestCase{
					ExperimentID:      experiment.ID,
					TestCaseVersionID: testCaseVersionID,
				}); terr != nil {
					return terr
				}
			}

			if terr = tx.ExperimentReady(experiment.ID); terr != nil {
				return terr
			}
		}
		return nil
	}); err != nil {
		var modalityMismatch errors.ModalityMismatchError
		if errors.As(err, &modalityMismatch) {
			return api.Error(http.StatusUnprocessableEntity, modalityMismatch, "")
		}
		var notReady errors.ExperimentNotReady
		if errors.As(err, &notReady) {
			return api.Error(http.StatusUnprocessableEntity, notReady, "experiment is not ready to be executed")
		}
		return s.ReplyStoreError(err, resource.Experiment)
	}

	for _, experiment := range prepared {
		if _, err = daikon.Enqueue(ctx, &gyro.EnqueueExperiment{ExperimentID: experiment.ID, EnqueueAll: true}); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not schedule experiment to run")
		}
	}

	// Redirect to the agent detail page.
	htmx.Redirect(c, http.StatusSeeOther, "/agents/"+agentID.String())
	return nil
}

func (s *Server) ListModelsOptions(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err    error
			models []*models.Model
		)

		if !htmx.IsHTMXRequest(c) {
			return api.Error(http.StatusNotAcceptable, errors.ErrHTMXOnly, "HTMX only")
		}

		in := &compass.ModelListOptionsRequest{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse model list query")
		}

		if models, err = s.store.ListModels(ctx, in.Filter(DefaultListOrder)); err != nil {
			return s.ReplyStoreError(err, resource.Model)
		}

		out := api.NewModelList(models, &in.PageQuery)
		data := scene.New(c).WithAPIData(out)

		// If a recommended model is provided, set the slug of the recommended model in the data.
		if in.RecommendedModel != "" {
			data["RecommendedModel"] = in.RecommendedModel
		}

		// Set the field name for the Compass experiment form. Pane zero is a valid
		// tab index and must use the same nested field name as every other pane.
		data["FieldName"] = fmt.Sprintf("experiments[%d].experiments[0].model_id", in.Pane)
		if in.Pane != 0 {
			data["Pane"] = in.Pane
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: data,
		})

		return nil
	}
}

//===========================================================================
// Private helpers
//===========================================================================

// compassRequestContext returns the request context with the verified access token
// attached so outbound Compass HTTP calls to /api/compass/... pass authenticate.
func compassRequestContext(c *gin.Context) context.Context {
	ctx := c.Request.Context()
	if tok, ok := gimlet.Get(c, gimlet.KeyAccessToken); ok {
		if s, ok := tok.(string); ok && s != "" {
			ctx = compass.ContextWithBearer(ctx, s)
		}
	}
	return ctx
}

// cloneMetricPtrs returns a copy of the metric pointer slice so response tasks
// do not alias the request body used during BindJSON.
func cloneMetricPtrs(src []*api.Metric) []*api.Metric {
	if len(src) == 0 {
		return nil
	}
	out := make([]*api.Metric, len(src))
	copy(out, src)
	return out
}
