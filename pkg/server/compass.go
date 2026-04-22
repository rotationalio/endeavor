package server

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/compass/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/flask"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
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

	in = &compass.GenerateDomainRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate domain request"))
		return
	}

	if in.Document == "" {
		c.JSON(http.StatusBadRequest, api.Error("document is required"))
		return
	}

	out, err := s.compass.GenerateDomain(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate domain"))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/domain.html", data)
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

	in = &compass.GenerateAgentPreviewRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse preview agent request"))
		return
	}

	// TODO: Move to a validate method.
	if in.Document == "" {
		c.JSON(http.StatusBadRequest, api.Error("document is required"))
		return
	}

	if in.Domain == "" {
		c.JSON(http.StatusBadRequest, api.Error("domain is required"))
		return
	}

	if in.Name == "" {
		c.JSON(http.StatusBadRequest, api.Error("name is required"))
		return
	}

	if in.Description == "" {
		c.JSON(http.StatusBadRequest, api.Error("description is required"))
		return
	}

	out, err := s.compass.GenerateAgentPreview(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not define business objective"))
		return
	}

	if out != nil {
		out.Name = in.Name
		out.Description = in.Description
		out.Document = in.Document
		out.Domain = in.Domain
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

	in = &compass.GenerateTasksAndMetricsRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate tasks and metrics request"))
		return
	}

	out, err := s.compass.GenerateTasksAndMetrics(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate tasks and metrics"))
		return
	}

	if out != nil {
		out.Document = in.Document
		out.Domain = in.Domain
		out.Task0 = in.Task0
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/tasks_and_metrics.html", data)
}

// CreateCompassAgentTasks creates multiple tasks and their associated metrics for an
// agent in one request for the Compass workflow.
func (s *Server) CreateCompassAgentTasks(c *gin.Context) {
	var (
		in       *compass.TasksAndMetrics
		err      error
		agentID  ulid.ULID
		response *compass.CompassTasksAndMetricsResponse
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
	span.SetAttributes(teltrace.UlidAttrs("agent.id", agentID)...)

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

	out := make([]*api.Task, 0, len(createdTasks))
	for _, task := range createdTasks {
		var apiTask *api.Task
		if apiTask, err = api.NewTask(task); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process created tasks"))
			return
		}
		out = append(out, apiTask)
	}

	response = &compass.CompassTasksAndMetricsResponse{
		Domain:   in.Domain,
		Document: in.Document,
		Task0:    in.Task0,
		Tasks:    out,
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

	in = &compass.GenerateTestCasesRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate test cases request"))
		return
	}

	if pane, err = strconv.Atoi(c.Query("pane")); err != nil {
		c.JSON(http.StatusBadRequest, api.Error("pane must be a valid integer"))
		return
	}

	out, err := s.compass.GenerateTestCases(c, in)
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
		in  compass.CreateCompassTestCasesRequest
		err error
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
	agentID := *session.AgentID
	span.SetAttributes(teltrace.UlidAttrs("agent.id", agentID)...)

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse create compass test cases request"))
		return
	}

	if len(in.TestCasesGroups) == 0 {
		c.JSON(http.StatusBadRequest, api.Error("test_cases must not be empty"))
		return
	}

	preparedCap := 0
	for _, g := range in.TestCasesGroups {
		preparedCap += len(g.TestCases)
	}
	prepared := make([]*models.TestCase, 0, preparedCap)

	seenTask := make(map[ulid.ULID]struct{}, len(in.TestCasesGroups))
	for _, g := range in.TestCasesGroups {
		if err = in.ValidateGroup(g, seenTask); err != nil {
			c.Error(err)
			c.JSON(http.StatusBadRequest, api.Error(err))
			return
		}

		seenTask[g.TaskID] = struct{}{}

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

		for _, tc := range g.TestCases {
			if tc.InputType == enum.MimeTypeUnknown {
				tc.InputType = dbTask.InputType
			}

			if tc.OutputType == enum.MimeTypeUnknown {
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

	response := &compass.CompassTestCasesResponse{
		Domain:   in.Domain,
		Document: in.Document,
		Task0:    in.Task0,
		Task1:    in.Task1,
	}

	data := scene.New(c).WithAPIData(response)

	c.HTML(http.StatusOK, "workspace/compass/partials/experiment.html", data)
}

func (s *Server) GenerateExperimentation(c *gin.Context) {
	var (
		in  *compass.GenerateExperimentRequest
		err error
	)
	_, _, spanEnd := newSpan(c, "api.generateExperimentation")
	defer func() { spanEnd("generated experiment", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &compass.GenerateExperimentRequest{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generate experimentation request"))
		return
	}

	out, err := s.compass.GenerateExperimentation(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate experimentation"))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/experiment.html", data)
}
