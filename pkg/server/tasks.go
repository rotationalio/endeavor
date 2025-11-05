package server

import (
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/flask"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListTasks(c *gin.Context) {
	var (
		err      error
		agentID  ulid.ULID
		tasks    *models.TaskPage
		in       *api.TaskListQuery
		out      *api.TaskList
		cursor   *models.ULIDCursor
		htmlName string
	)

	// Parse the agent ID from the URL parameters
	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("agent not found"))
		return
	}

	// Parse the list query parameters
	in = &api.TaskListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse task list query"))
		return
	}

	// Create the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if tasks, err = s.store.ListTasks(c.Request.Context(), agentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list tasks"))
		return
	}

	if out, err = api.NewTaskList(tasks); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process tasks list request"))
		return
	}

	switch c.Query("view") {
	case "testcases":
		htmlName = "partials/tasks/list_testcases.html"
	default:
		htmlName = "partials/tasks/list.html"
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: htmlName,
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateTask(c *gin.Context) {
	var (
		err     error
		in      *api.Task
		task    *models.Task
		out     *api.Task
		agentID ulid.ULID
		tx      txn.Txn
	)

	ctx := c.Request.Context()

	// Parse the agent ID from the URL parameters
	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("agent not found"))
		return
	}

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
	if tx, err = s.store.Begin(ctx, &sql.TxOptions{ReadOnly: false}); err != nil {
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
	telemetry.TasksCreatedCounter.Add(c.Request.Context(), 1, metric.WithAttributes(
		semconv.UserID("TODO"),            //FIXME: add user ID here
		semconv.ServiceInstanceID("TODO"), //FIXME: organization ID here
		//FIXME: other attributes?
	))

	// If this is an HTMX request, redirect to the task detail page.
	if htmx.IsHTMXRequest(c) {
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

func (s *Server) GetTask(c *gin.Context) {
	var (
		err      error
		id       ulid.ULID
		task     *models.Task
		out      *api.Task
		htmlName string
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Get the task from the store
	if task, err = s.store.RetrieveTask(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("task not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve task"))
		return
	}

	// Convert the task to the API type
	if out, err = api.NewTask(task); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process task retrieval request"))
		return
	}

	// Return the appropriate HTML view.
	switch c.Query("modal") {
	case "edit":
		htmlName = "partials/tasks/edit.html"
	case "delete":
		s.DeleteModalView(c, "task", task.Name, "/v1/tasks/"+id.String())
		return
	default:
		htmlName = "partials/tasks/detail.html"
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: htmlName,
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateTask(c *gin.Context) {
	var (
		err  error
		id   ulid.ULID
		in   *api.Task
		task *models.Task
		out  *api.Task
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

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
	if err = s.store.UpdateTask(c.Request.Context(), task); err != nil {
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

func (s *Server) DeleteTask(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Delete the task from the store
	if err = s.store.DeleteTask(c.Request.Context(), id); err != nil {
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
