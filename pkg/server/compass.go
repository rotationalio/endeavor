package server

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/compass/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/flask"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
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

	// Carry request fields the UI and follow-up Compass steps need (upstream JSON may omit them).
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

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/tasks_and_metrics.html", data)
}

// bulkCreateCompassAgentTasksRequest is the JSON body for [Server.BulkCreateCompassAgentTasks].
type bulkCreateCompassAgentTasksRequest struct {
	Tasks []*api.Task `json:"tasks"`
}

// bulkCreateCompassAgentTasksResponse is returned after successfully creating all tasks.
type bulkCreateCompassAgentTasksResponse struct {
	Tasks []*api.Task `json:"tasks"`
}

// BulkCreateCompassAgentTasks creates multiple tasks (and their embedded metrics) for an
// agent in one request, intended for the Compass flow. Tasks are deduplicated by trimmed
// name (case-insensitive, first occurrence wins). All creates run in a single transaction.
func (s *Server) BulkCreateCompassAgentTasks(c *gin.Context) {
	var (
		in      bulkCreateCompassAgentTasksRequest
		err     error
		agentID ulid.ULID
		tx      txn.Txn
	)
	ctx, span, spanEnd := newSpan(c, "api.bulkCreateCompassAgentTasks")
	defer func() { spanEnd("bulk created compass agent tasks", err) }()

	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("agent not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("agent.id", agentID)...)

	if err = c.BindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse bulk create tasks request"))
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

	createdModels := make([]*models.Task, 0, len(deduped))

	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create tasks"))
		return
	}
	defer tx.Rollback()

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

		if err = tx.CreateTask(task); err != nil {
			if errors.Is(err, errors.ErrAlreadyExists) {
				c.JSON(http.StatusConflict, api.Error("task already exists"))
				return
			}
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not create task"))
			return
		}

		createdModels = append(createdModels, task)
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create tasks"))
		return
	}

	if telemetry.TasksCreatedCounter != nil {
		for range createdModels {
			telemetry.TasksCreatedCounter.Add(c.Request.Context(), 1, metric.WithAttributeSet(attribute.NewSet(
				telemetry.UserAttributes(c)...,
			)))
		}
	}

	out := make([]*api.Task, 0, len(createdModels))
	for _, task := range createdModels {
		var apiTask *api.Task
		if apiTask, err = api.NewTask(task); err != nil {
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not process created tasks"))
			return
		}
		out = append(out, apiTask)
	}

	c.JSON(http.StatusCreated, bulkCreateCompassAgentTasksResponse{Tasks: out})
}

func (s *Server) GenerateTestCases(c *gin.Context) {
	var (
		in  *compass.GenerateTestCasesRequest
		err error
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

	out, err := s.compass.GenerateTestCases(c, in)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not generate test cases"))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "workspace/compass/partials/test_cases.html", data)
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
