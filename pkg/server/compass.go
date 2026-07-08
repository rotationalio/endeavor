package server

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/compass/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/flask"
	"go.rtnl.ai/endeavor/pkg/media"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/ulid"
)

func (s *Server) GenerateDomain(c *gin.Context) {
	var (
		in  *compass.GenerateDomainRequest
		err error
	)

	_, _, spanEnd := newSpan(c, "api.getDomain")
	defer func() { spanEnd("got domain", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate domain request"))
		return
	}

	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	out, err := s.compass.GenerateDomain(compassRequestContext(c), in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate domain"))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/domain.html", data)
}

func (s *Server) DeleteContext(c *gin.Context) {
	var (
		err error
	)
	_, _, spanEnd := newSpan(c, "api.deleteContext")
	defer func() { spanEnd("deleted context", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	c.HTML(http.StatusOK, "workspace/compass/partials/delete_context.html", nil)
}

func (s *Server) GenerateAgentPreview(c *gin.Context) {
	var (
		in  *compass.GenerateAgentPreviewRequest
		err error
	)
	_, _, spanEnd := newSpan(c, "api.defineBusinessObjective")
	defer func() { spanEnd("defined business objective", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse preview agent request"))
		return
	}

	if err = in.Validate(); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	out, err := s.compass.GenerateAgentPreview(compassRequestContext(c), in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not define business objective"))
		return
	}

	// Pass the name and description to be included in the response.
	// This is needed because the preview step is rendered before the agent is created.
	if out.Name == "" {
		out.Name = in.Name
	}

	if out.Description == "" {
		out.Description = in.Description
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/preview_agent.html", data)
}

func (s *Server) GenerateTasksAndMetrics(c *gin.Context) {
	var (
		in  *compass.GenerateTasksAndMetricsRequest
		err error
	)
	_, _, spanEnd := newSpan(c, "api.createTasksAndMetrics")
	defer func() { spanEnd("created tasks and metrics", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate tasks and metrics request"))
		return
	}

	out, err := s.compass.GenerateTasksAndMetrics(compassRequestContext(c), in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate tasks and metrics"))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/tasks_and_metrics.html", data)
}

func (s *Server) DeleteCompassAgentTask(c *gin.Context) {
	var (
		err  error
		pane int
	)
	_, _, spanEnd := newSpan(c, "api.deleteCompassAgentTask")
	defer func() { spanEnd("deleted compass agent task", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("pane must be a valid integer"))
		return
	}

	out := &compass.DeleteTaskResponse{
		Pane: pane,
	}

	c.Header(htmx.HXTriggerAfterSettle, "compass-task-deleted")

	c.HTML(http.StatusOK, "workspace/compass/partials/delete_task.html", out)
}

func (s *Server) DeleteCompassAgentMetric(c *gin.Context) {
	var (
		err    error
		pane   int
		metric int
	)
	_, _, spanEnd := newSpan(c, "api.deleteCompassAgentMetric")
	defer func() { spanEnd("deleted compass agent metric", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("pane must be a valid integer"))
		return
	}

	if metric, err = strconv.Atoi(c.Query("metric")); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("metric must be a valid integer"))
		return
	}

	out := &compass.DeleteMetricResponse{
		Pane:   pane,
		Metric: metric,
	}

	c.Header(htmx.HXTriggerAfterSettle, "compass-metric-deleted")

	c.HTML(http.StatusOK, "workspace/compass/partials/delete_metric.html", out)
}

// CreateCompassAgentTasks creates multiple tasks and their associated metrics for an
// agent in one request for the Compass workflow.
func (s *Server) CreateCompassAgentTasks(c *gin.Context) {
	var (
		in      *compass.TasksAndMetrics
		err     error
		agentID ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.createCompassAgentTasks")
	defer func() { spanEnd("bulk created compass agent tasks", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("agent not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Agent, agentID))

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse create compass agent tasks request"))
		return
	}

	if len(in.Tasks) == 0 {
		c.JSON(http.StatusBadRequest, api.Error("tasks must not be empty"))
		return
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
		c.JSON(http.StatusBadRequest, api.Error("tasks must not be empty"))
		return
	}

	prepared := make([]*models.Task, 0, len(deduped))
	for _, taskIn := range deduped {
		var task *models.Task

		if err = taskIn.Validate(true); err != nil {
			c.Error(err)
			c.JSON(http.StatusUnprocessableEntity, api.Error(err))
			return
		}

		if task, err = taskIn.Model(); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not convert task data"))
			return
		}
		task.AgentID = agentID
		task.AddMetrics(flask.ListComputedMetrics()...)
		prepared = append(prepared, task)
	}

	var createdTasks []*models.Task
	if createdTasks, err = s.store.CreateCompassAgentTasks(ctx, prepared); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("task already exist"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create compass agent tasks"))
		return
	}

	if telemetry.TasksCreatedCounter != nil {
		for range createdTasks {
			telemetry.TasksCreatedCounter.Add(c.Request.Context(), 1, metric.WithAttributeSet(attribute.NewSet(
				telemetry.UserAttributes(c)...,
			)))
		}
	}

	if len(createdTasks) != len(deduped) {
		c.JSON(http.StatusInternalServerError, api.Error("could not process created tasks"))
		return
	}
	out := make([]*api.Task, 0, len(createdTasks))
	for i, task := range createdTasks {
		var apiTask *api.Task
		if apiTask, err = api.NewTask(task); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process created tasks"))
			return
		}
		// Metrics from the save request (same order as deduped / createdTasks); avoids an extra read.
		apiTask.Metrics = cloneMetricPtrs(deduped[i].Metrics)
		out = append(out, apiTask)
	}

	response := &compass.CompassTasksAndMetricsResponse{
		Tasks: out,
	}

	data := scene.New(c).WithAPIData(response)

	c.HTML(http.StatusOK, "workspace/compass/partials/test_cases.html", data)
}

// GenerateTestCases returns an HTML fragment for test cases generated for a task.
func (s *Server) GenerateTestCases(c *gin.Context) {
	var (
		in   *compass.GenerateTestCasesRequest
		err  error
		pane int
	)
	_, _, spanEnd := newSpan(c, "api.generateTestCases")
	defer func() { spanEnd("generated test cases", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate test cases request"))
		return
	}

	if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("pane must be a valid integer"))
		return
	}

	out, err := s.compass.GenerateTestCases(compassRequestContext(c), in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate test cases"))
		return
	}

	out.Pane = pane

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/test_cases_list.html", data)
}

func (s *Server) CreateCompassTestCases(c *gin.Context) {
	var (
		in      compass.CreateCompassTestCasesRequest
		err     error
		agentID ulid.ULID
	)

	ctx, span, spanEnd := newSpan(c, "api.createCompassTestCases")
	defer func() { spanEnd("created compass test cases", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	// Get the agent ID from the session.
	session := scene.GetSession(c)
	if session == nil || session.AgentID == nil {
		c.JSON(http.StatusBadRequest, api.Error("agent not found"))
		return
	}
	agentID = *session.AgentID
	span.SetAttributes(attrs.ULID(resource.Agent, agentID))

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse create compass test cases request"))
		return
	}

	if len(in.TestCasesGroups) == 0 {
		c.JSON(http.StatusBadRequest, api.Error("test_cases must not be empty"))
		return
	}

	seenTask := make(map[ulid.ULID]struct{}, len(in.TestCasesGroups))
	preparedCap := 0
	for _, g := range in.TestCasesGroups {
		if err = in.ValidateGroup(g, seenTask); err != nil {
			c.Error(err)
			c.JSON(http.StatusBadRequest, api.Error(err))
			return
		}

		seenTask[g.TaskID] = struct{}{}
		preparedCap += len(g.TestCases)
	}

	prepared := make([]*models.TestCase, 0, preparedCap)
	distinctTasks := make([]*models.Task, 0, len(in.TestCasesGroups))

	for _, g := range in.TestCasesGroups {
		var dbTask *models.Task
		if dbTask, err = s.store.RetrieveTask(ctx, g.TaskID); err != nil {
			if errors.Is(err, errors.ErrNotFound) {
				c.JSON(http.StatusNotFound, api.Error("task not found"))
				return
			}
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not load task"))
			return
		}

		// Verify the task belongs to the agent.
		if dbTask.AgentID != agentID {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}

		distinctTasks = append(distinctTasks, dbTask)

		for _, tc := range g.TestCases {
			if tc.InputType == media.UnknownMediaType {
				tc.InputType = dbTask.InputType
			}

			if tc.OutputType == media.UnknownMediaType {
				tc.OutputType = dbTask.OutputType
			}

			if err = tc.Validate(true); err != nil {
				c.Error(err)
				c.JSON(http.StatusUnprocessableEntity, api.Error(err))
				return
			}

			var testCase *models.TestCase
			if testCase, err = tc.Model(); err != nil {
				c.Error(err)
				c.JSON(http.StatusInternalServerError, api.Error("could not convert test case data"))
				return
			}

			testCase.TaskID = g.TaskID
			prepared = append(prepared, testCase)
		}
	}

	// Store test cases in the database.
	if _, err = s.store.CreateCompassTestCases(ctx, prepared); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("test case already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create compass test cases"))
		return
	}

	// Build the task list for the experiments partial. Metrics are loaded per task so
	// the experiment generation request can include them via the compass-task1 hidden fields.
	apiTasks := make([]*api.Task, 0, len(distinctTasks))
	for _, dbTask := range distinctTasks {
		var apiTask *api.Task
		if apiTask, err = api.NewTask(dbTask); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process tasks for experiments view"))
			return
		}

		var metricPage *models.MetricPage
		if metricPage, err = s.store.ListMetrics(ctx, dbTask.ID, nil); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not load metrics for experiments view"))
			return
		}
		apiTask.Metrics = make([]*api.Metric, 0, len(metricPage.Metrics))
		for _, mm := range metricPage.Metrics {
			apiTask.Metrics = append(apiTask.Metrics, api.NewMetric(mm))
		}

		apiTasks = append(apiTasks, apiTask)
	}

	response := &compass.CompassTestCasesResponse{
		Tasks: apiTasks,
	}

	data := scene.New(c).WithAPIData(response)
	c.HTML(http.StatusOK, "workspace/compass/partials/experiment.html", data)
}

func (s *Server) DeleteCompassTestCases(c *gin.Context) {
	var (
		err  error
		pane int
	)

	_, _, spanEnd := newSpan(c, "api.deleteCompassTestCases")
	defer func() { spanEnd("deleted compass test cases", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("pane must be a valid integer"))
		return
	}

	out := &compass.DeleteResponse{
		Pane: pane,
	}

	c.Header(htmx.HXTriggerAfterSettle, "compass-test-case-deleted")

	c.HTML(http.StatusOK, "workspace/compass/partials/delete_test_case.html", out)
}

// GenerateExperiments returns an HTML fragment for experiments generated for a task.
func (s *Server) GenerateExperiments(c *gin.Context) {
	var (
		in     *compass.GenerateExperimentsRequest
		err    error
		pane   int
		llms   *models.LLMPage
		cursor *models.ULIDCursor
	)
	ctx, _, spanEnd := newSpan(c, "api.generateExperiments")
	defer func() { spanEnd("generated experiments", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate experiments request"))
		return
	}

	// Get the names of LLMs saved in the registry.
	if llms, err = s.store.ListLLMs(ctx, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list LLMs"))
		return
	} else {
		llmNames := make([]string, 0, len(llms.LLMs))
		for _, llm := range llms.LLMs {
			llmNames = append(llmNames, llm.Slug)
		}
		in.LLMs = llmNames
	}

	// Get the pane from the query parameters. The pane is the index of the active experiment tab.
	// This is used to display the correct experiment results in the UI.
	if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("pane must be a valid integer"))
		return
	}

	out, err := s.compass.GenerateExperiments(compassRequestContext(c), in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate experiments"))
		return
	}

	out.Pane = pane

	data := scene.New(c).WithAPIData(out)
	c.HTML(http.StatusOK, "workspace/compass/partials/experiment_list.html", data)
}

func (s *Server) CreateCompassExperiments(c *gin.Context) {
	var (
		in      *compass.CreateCompassExperimentsRequest
		err     error
		agentID ulid.ULID
	)

	ctx, span, spanEnd := newSpan(c, "api.createCompassExperiments")
	defer func() { spanEnd("created compass experiments", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	// Get agent ID from the session.
	session := scene.GetSession(c)
	if session == nil || session.AgentID == nil {
		c.JSON(http.StatusBadRequest, api.Error("agent not found"))
		return
	}
	agentID = *session.AgentID
	span.SetAttributes(attrs.ULID(resource.Agent, agentID))

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse create compass experiments request"))
		return
	}

	if len(in.ExperimentsGroups) == 0 {
		c.JSON(http.StatusBadRequest, api.Error("experiments must not be empty"))
		return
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
			if errors.Is(err, errors.ErrNotFound) {
				c.JSON(http.StatusNotFound, api.Error("task not found"))
				return
			}
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not load task"))
			return
		}

		// Verify the task belongs to the agent.
		if dbTask.AgentID != agentID {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}

		for _, e := range g.Experiments {
			if err = e.Validate(c.Request.Method); err != nil {
				c.Error(err)
				c.JSON(http.StatusUnprocessableEntity, api.Error(err))
				return
			}

			var experiment *models.Experiment
			if experiment, err = e.Model(); err != nil {
				c.Error(err)
				c.JSON(http.StatusInternalServerError, api.Error("could not convert experiment data"))
				return
			}

			experiment.TaskID = g.TaskID
			prepared = append(prepared, experiment)
		}
	}

	// Store experiments in the database.
	if _, err = s.store.CreateCompassExperiments(ctx, prepared); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("experiment already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create compass experiments"))
		return
	}

	// Redirect to the agent detail page.
	htmx.Redirect(c, http.StatusSeeOther, "/agents/"+agentID.String())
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
			return compass.ContextWithBearer(ctx, s)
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
