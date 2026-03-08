package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/flask"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListTasks(c *gin.Context) {
	ctx, span := Span(c, "api.listTasks")
	defer span.End()

	out, err := s.fetchTasks(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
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
	ctx, span := Span(c, "api.listExperimentsByTask")
	defer span.End()

	out, err := s.fetchTasks(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/management.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListTestCasesByTask(c *gin.Context) {
	ctx, span := Span(c, "api.listTestCasesByTask")
	defer span.End()

	out, err := s.fetchTasks(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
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
	ctx, span := Span(c, "api.listTaskOptions")
	defer span.End()

	out, err := s.fetchTasks(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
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

func (s *Server) fetchTasks(ctx context.Context, c *gin.Context) (out *api.TaskList, _ *HTTPError) {
	var (
		err     error
		agentID ulid.ULID
		tasks   *models.TaskPage
		in      *api.TaskListQuery
		cursor  *models.ULIDCursor
	)

	// Parse the agent ID from the URL parameters
	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &HTTPError{
			code:  http.StatusNotFound,
			reply: api.Error("agent not found"),
		}
	}

	// Parse the list query parameters
	in = &api.TaskListQuery{}
	if err = c.BindQuery(in); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusBadRequest,
			reply: api.Error("could not parse task list query"),
		}
	}

	// Create the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		return nil, &HTTPError{
			code:  http.StatusUnprocessableEntity,
			reply: api.Error(err),
		}
	}

	if tasks, err = s.store.ListTasks(ctx, agentID, cursor); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not list tasks"),
		}
	}

	if out, err = api.NewTaskList(tasks); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not process tasks list request"),
		}
	}

	return out, nil
}

func (s *Server) CreateTask(c *gin.Context) {
	ctx, span := Span(c, "api.createTask")
	defer span.End()

	var (
		err     error
		in      *api.Task
		task    *models.Task
		out     *api.Task
		agentID ulid.ULID
		tx      txn.Txn
	)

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

func (s *Server) RetrieveTask(c *gin.Context) {
	ctx, span := Span(c, "api.retrieveTask")
	defer span.End()

	out, err := s.retrieveTask(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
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
	ctx, span := Span(c, "api.editTask")
	defer span.End()

	out, err := s.retrieveTask(ctx, c)
	if err != nil {
		if err.err != nil {
			c.Error(err.err)
		}
		c.JSON(err.code, err.reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/forms/edit.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) retrieveTask(ctx context.Context, c *gin.Context) (out *api.Task, _ *HTTPError) {
	var (
		err  error
		id   ulid.ULID
		task *models.Task
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &HTTPError{
			code:  http.StatusNotFound,
			reply: api.Error("task not found"),
		}
	}

	// Get the task from the store
	if task, err = s.store.RetrieveTask(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, &HTTPError{
				code:  http.StatusNotFound,
				reply: api.Error("task not found"),
			}
		}
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not retrieve task"),
		}
	}

	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "task", task.Name, "/v1/tasks/"+id.String())
		return nil, nil
	}

	// Convert the task to the API type
	if out, err = api.NewTask(task); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not process task retrieval request"),
		}
	}

	return out, nil
}

func (s *Server) UpdateTask(c *gin.Context) {
	ctx, span := Span(c, "api.updateTask")
	defer span.End()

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

func (s *Server) DeleteTask(c *gin.Context) {
	ctx, span := Span(c, "api.deleteTask")
	defer span.End()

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
