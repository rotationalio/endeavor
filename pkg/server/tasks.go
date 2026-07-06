package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v1"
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

func (s *Server) ListTasksV1(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.TaskList
	)
	ctx, _, spanEnd := newSpan(c, "api.listTasks")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed tasks", e)
	}()

	out, herr = s.fetchTasks(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListExperimentsByTask(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.TaskList
	)
	ctx, _, spanEnd := newSpan(c, "api.listExperimentsByTask")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed experiments for task", e)
	}()

	out, herr = s.fetchTasks(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/management.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListEvaluationsByTask(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.TaskList
	)
	ctx, _, spanEnd := newSpan(c, "api.listEvaluationsByTask")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed evaluations for task", e)
	}()

	out, herr = s.fetchTasks(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/evaluations/partials/management.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListTestCasesByTask(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.TaskList
	)
	ctx, _, spanEnd := newSpan(c, "api.listTestCasesByTask")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed test cases for task", e)
	}()

	out, herr = s.fetchTasks(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/testcases/partials/management.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListTaskOptions(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.TaskList
	)
	ctx, _, spanEnd := newSpan(c, "api.listTaskOptions")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed task options", e)
	}()

	out, herr = s.fetchTasks(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	// Set the task ID to match the task selected in the session or the first task in the list.
	selectedTaskID, perr := ulid.Parse(c.Query("selected"))
	if perr != nil {
		selectedTaskID = ulid.ULID{}
	}

	data := scene.New(c).WithAPIData(out)
	data["SelectedTaskID"] = selectedTaskID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/options.html",
		HTMLData: data,
	})
}

func (s *Server) fetchTasks(ctx context.Context, c *gin.Context) (out *api.TaskList, _ *errors.HTTPError) {
	var (
		err     error
		agentID ulid.ULID
		tasks   *models.TaskPage
		in      *api.TaskListQuery
		cursor  *models.ULIDCursor
	)

	// Parse the agent ID from the URL parameters
	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &errors.HTTPError{
			Status: http.StatusNotFound,
			Reply:  api.Error("agent not found"),
		}
	}
	trace.SpanFromContext(ctx).SetAttributes(teltrace.UlidAttrs("agent.id", agentID)...)

	// Parse the list query parameters
	in = &api.TaskListQuery{}
	if err = c.BindQuery(in); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusBadRequest,
			Reply:  api.Error("could not parse task list query"),
		}
	}

	// Create the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusUnprocessableEntity,
			Reply:  api.Error(err),
		}
	}

	if tasks, err = s.store.ListTasks(ctx, agentID, cursor); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not list tasks"),
		}
	}

	if out, err = api.NewTaskList(tasks); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process tasks list request"),
		}
	}

	return out, nil
}

func (s *Server) CreateTaskV1(c *gin.Context) {
	var (
		err     error
		in      *api.Task
		task    *models.Task
		out     *api.Task
		agentID ulid.ULID
		tx      txn.Txn
	)
	ctx, span, spanEnd := newSpan(c, "api.createTask")
	defer func() { spanEnd("created task", err) }()

	// Parse the agent ID from the URL parameters
	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("agent not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("agent.id", agentID)...)

	// Bind the request body to the task model
	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse task data"))
		return
	}

	// Validate the task input
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API task to a store model
	if task, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert task data"))
		return
	}
	task.AgentID = agentID

	// Create a read-write transaction for the task creation
	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create task"))
		return
	}
	defer tx.Rollback()

	// Load computed metrics for the task
	// TODO: Allow users to specify computed metrics when creating tasks
	task.AddMetrics(flask.ListComputedMetrics()...)

	// Create the task in the store
	if err = tx.CreateTask(task); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("task already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create task"))
		return
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create task"))
		return
	}

	// Telemetry metric
	if telemetry.TasksCreatedCounter != nil {
		telemetry.TasksCreatedCounter.Add(c.Request.Context(), 1, metric.WithAttributeSet(attribute.NewSet(
			telemetry.UserAttributes(c)...,
		)))
	}

	// If this is an HTMX request, redirect to the task detail page if the request did not originate on the
	// test case management or evaluation management page.
	if htmx.IsHTMXRequest(c) {
		if c.Query("page") == "test-case-management" || c.Query("page") == "evaluation-management" {
			htmx.TriggerCreateEvent(c, htmx.HTMXTask)
			return
		}
		htmx.Redirect(c, http.StatusSeeOther, "/tasks/"+task.Slug)
		return
	}

	// Convert the task to the API type
	if out, err = api.NewTask(task); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process task creation request"))
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) RetrieveTaskV1(c *gin.Context) {
	var (
		hep *errors.HTTPError
		out *api.Task
	)
	ctx, _, spanEnd := newSpan(c, "api.retrieveTask")
	defer func() {
		var e error
		if hep != nil && hep.Err != nil {
			e = hep.Err
		}
		spanEnd("retrieved task", e)
	}()

	out, hep = s.retrieveTask(ctx, c)
	if hep != nil {
		if hep.Err != nil {
			c.Error(hep.Err)
		}
		c.JSON(hep.Status, hep.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) EditTask(c *gin.Context) {
	var (
		hep *errors.HTTPError
		out *api.Task
	)
	ctx, _, spanEnd := newSpan(c, "api.editTask")
	defer func() {
		var e error
		if hep != nil && hep.Err != nil {
			e = hep.Err
		}
		spanEnd("loaded task for edit", e)
	}()

	out, hep = s.retrieveTask(ctx, c)
	if hep != nil {
		if hep.Err != nil {
			c.Error(hep.Err)
		}
		c.JSON(hep.Status, hep.Reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/forms/edit.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) retrieveTask(ctx context.Context, c *gin.Context) (out *api.Task, _ *errors.HTTPError) {
	var (
		err  error
		id   ulid.ULID
		task *models.Task
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &errors.HTTPError{
			Status: http.StatusNotFound,
			Reply:  api.Error("task not found"),
		}
	}
	trace.SpanFromContext(ctx).SetAttributes(teltrace.UlidAttrs("task.id", id)...)

	// Get the task from the store
	if task, err = s.store.RetrieveTask(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, &errors.HTTPError{
				Status: http.StatusNotFound,
				Reply:  api.Error("task not found"),
			}
		}
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not retrieve task"),
		}
	}

	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "task", task.Name, "/v1/tasks/"+id.String())
		return nil, nil
	}

	// Convert the task to the API type
	if out, err = api.NewTask(task); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process task retrieval request"),
		}
	}

	return out, nil
}

func (s *Server) UpdateTaskV1(c *gin.Context) {
	var (
		err  error
		id   ulid.ULID
		in   *api.Task
		task *models.Task
		out  *api.Task
	)
	ctx, span, spanEnd := newSpan(c, "api.updateTask")
	defer func() { spanEnd("updated task", err) }()

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("task.id", id)...)

	// Bind the request body to the task model
	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse task data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the task input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API task to a store model
	if task, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert task data"))
		return
	}

	// Update the task in the store
	if err = s.store.UpdateTask(ctx, task); err != nil {
		switch {
		case errors.Is(err, errors.ErrNotFound):
			c.JSON(http.StatusNotFound, api.Error("task not found"))
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("could not update task, changes conflict with an existing task"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not update task"))
		}
		return
	}

	// Handle HTMX requests
	if htmx.TriggerUpdateEvent(c, htmx.HTMXTask) {
		return
	}

	// Convert the task back to the API type
	if out, err = api.NewTask(task); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated task data"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteTaskV1(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteTask")
	defer func() { spanEnd("deleted task", err) }()

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("task.id", id)...)

	// Delete the task from the store
	if err = s.store.DeleteTask(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete task"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXTask) {
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
