package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListTasks(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err     error
		in      *api.TaskListQuery
		out     *api.TaskList
		tasks   []*models.Task
		agentID ulid.ULID
	)

	// Parse the agent ID from the URL parameters
	// TODO: parse ULID or SLUG here.
	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		return api.Error(http.StatusNotFound, err, "agent not found")
	}

	// Set the agent ID on the span
	// TODO: rename teltrace to "attrs" and have a ULID() function to easily return one KV.
	trace.SpanFromContext(ctx).SetAttributes(teltrace.UlidAttrs("agent.id", agentID)...)

	// Parse the task list query
	in = &api.TaskListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task list query")
	}

	filter := in.Filter(DefaultListOrder).Where("agent_id", filter.Eq, agentID)
	if tasks, err = s.storev2.ListTasks(ctx, filter); err != nil {
		return s.ReplyStoreError(err, "task")
	}

	out = api.NewTaskList(tasks, &in.PageQuery)

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

func (s *Server) CreateTask(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err     error
		in      *api.Task
		task    *models.Task
		agentID ulid.ULID
	)

	// Parse the agent ID from the URL parameters
	// TODO: parse ULID or SLUG here.
	if agentID, err = ulid.Parse(c.Param("id")); err != nil {
		return api.Error(http.StatusNotFound, err, "agent not found")
	}

	// Set the agentID on the span
	// TODO: rename teltrace to "attrs" and have a ULID() function to easily return one KV.
	trace.SpanFromContext(ctx).SetAttributes(teltrace.UlidAttrs("agent.id", agentID)...)

	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task data")
	}

	if err = in.Validate(true); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate task data")
	}

	if task, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process task data")
	}

	// Associate the task with the agent
	task.AgentID = agentID

	if err = s.storev2.CreateTask(ctx, task); err != nil {
		return s.ReplyStoreError(err, "task")
	}

	// Telemetry Task Created Metric
	// TODO: reduce the boilerplate (e.g. the nil check) for updating counters.
	if telemetry.TasksCreatedCounter != nil {
		telemetry.TasksCreatedCounter.Add(ctx, 1, metric.WithAttributeSet(attribute.NewSet(
			telemetry.UserAttributes(c)...,
		)))
	}

	// TODO: can we use HTMX headers to determine handling here?
	if htmx.IsHTMXRequest(c) {
		if page := c.Query("page"); page == "test-case-management" || page == "evaluation-management" {
			htmx.TriggerCreateEvent(c, htmx.HTMXTask)
			return nil
		}
		htmx.Redirect(c, http.StatusSeeOther, "/tasks/"+task.Slug)
		return nil
	}

	// Return a JSON response for the created task.
	c.JSON(http.StatusCreated, api.NewTask(task))
	return nil
}

const (
	taskDetailTemplate = "studio/tasks/partials/single.html"
	taskEditTemplate   = "studio/tasks/forms/edit.html"
	taskDeleteTemplate = "components/modals/delete.html"
	taskResource       = "task"
)

func (s *Server) RetrieveTask(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err  error
			id   ulid.ULID
			task *models.Task
			out  *api.Task
		)

		// TODO: parse ULID or SLUG here.
		if id, herr = s.ParseULID(c, "id"); herr != nil {
			return herr
		}

		// Set the task ID on the span
		// TODO: rename teltrace to "attrs" and have a ULID() function to easily return one KV.
		trace.SpanFromContext(ctx).SetAttributes(teltrace.UlidAttrs("task.id", id)...)

		// Retrieve the task from the database
		if task, err = s.storev2.RetrieveTask(ctx, id); err != nil {
			return s.ReplyStoreError(err, "task")
		}

		// NOTE the handling for the delete modal is handled the same way as edit.
		out = api.NewTask(task)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(taskResource, out.Name, out.URL(true)).WithAPIData(out),
		})
		return nil
	}
}

func (s *Server) UpdateTask(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err  error
		id   ulid.ULID
		in   *api.Task
		task *models.Task
	)

	// TODO: parse ULID or SLUG here.
	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task data")
	}

	if err = in.Validate(false); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate task data")
	}

	if task, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process task data")
	}

	// Ensure the model ID is set from the URL parameters and update
	task.ID = id
	if err = s.storev2.UpdateTask(ctx, task); err != nil {
		return s.ReplyStoreError(err, "task")
	}

	// Handle HTMX requests
	if htmx.TriggerUpdateEvent(c, htmx.HTMXTask) {
		// TODO: Update task session.
		return nil
	}

	c.JSON(http.StatusOK, api.NewTask(task))
	return nil
}

func (s *Server) DeleteTask(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	// TODO: parse ULID or SLUG here.
	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.storev2.DeleteTask(ctx, id); err != nil {
		return s.ReplyStoreError(err, "task")
	}

	// TODO: convert task counter to UpDownCounter and decrement here.

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXTask) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}
