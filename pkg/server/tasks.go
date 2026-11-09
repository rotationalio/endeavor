package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/x/validation"
)

//============================================================================
// Task Management
//============================================================================

const (
	tasksListTemplate        = "studio/tasks/partials/list.html"
	generationsTasksTemplate = "studio/generations/partials/tasks.html"
)

func (s *Server) ListTasks(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err     error
			in      *api.TaskListQuery
			out     *api.TaskList
			tasks   []*api.Task
			agentID any
		)

		// Parse the agent ID from the URL parameters
		if agentID, herr = ParseIdentifier(c, "id"); herr != nil {
			return herr
		}

		// Set the agent ID on the span
		trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Agent, agentID))

		// Parse the task list query
		in = &api.TaskListQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse task list query")
		}

		if tasks, err = operations.ListTasks(ctx, s.store, fmt.Sprint(agentID), in.Filter(DefaultListOrder)); err != nil {
			return s.taskOperationError(err, "could not validate task query")
		}

		out = &api.TaskList{Page: paging.NewPage(&in.PageQuery), Tasks: tasks}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})
		return nil
	}
}

func (s *Server) CreateTask(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		in      api.TaskCreate
		task    *api.Task
		agentID any
	)

	// Parse the agent ID from the URL parameters
	if agentID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Set the agentID on the span
	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Agent, agentID))

	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task data")
	}

	if task, err = operations.CreateTask(ctx, s.store, fmt.Sprint(agentID), in); err != nil {
		return s.taskOperationError(err, "could not validate task data")
	}

	// Telemetry Task Created Metric
	telemetry.IncrTasksCounter(ctx, telemetry.UserAttributes(c)...)

	// TODO: can we use HTMX headers to determine handling here?
	if htmx.IsHTMXRequest(c) {
		if page := c.Query("page"); page == "test-case-management" || page == "evaluation-management" {
			htmx.TriggerCreateEvent(c, resource.Task)
			return nil
		}
		htmx.Redirect(c, http.StatusSeeOther, "/tasks/"+task.Slug)
		return nil
	}

	// Return a JSON response for the created task.
	c.JSON(http.StatusCreated, task)
	return nil
}

const (
	taskDetailTemplate = "studio/tasks/partials/single.html"
	taskEditTemplate   = "studio/tasks/forms/edit.html"
	taskDeleteTemplate = "components/modals/delete.html"
)

func (s *Server) RetrieveTask(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err  error
			id   any
			task *models.Task
			out  *api.Task
		)

		if id, herr = ParseIdentifier(c, "id"); herr != nil {
			return herr
		}

		// Set the task ID on the span
		trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Task, id))

		// Retrieve the task from the database
		if task, err = s.store.RetrieveTask(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		// TODO: Fix NaN error in stats package.
		// This is a temporary workaround to avoid the NaN error.
		if task != nil {
			task.Usage = nil
		}

		// NOTE: the handling for the delete modal is handled the same way as edit.
		out = api.NewTask(task)
		data := scene.New(c).WithResource(resource.Task, out.Name, out.URL(true)).WithAPIData(out)
		if htmlName == taskDetailTemplate {
			var deployable []*models.Experiment
			if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
				deployable, terr = tx.NonDeployedExperiments(id)
				return terr
			}); err != nil {
				return s.ReplyStoreError(err, resource.Experiment)
			}
			out.IsDeployable = len(deployable) > 0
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

func (s *Server) UpdateTask(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		id    any
		in    api.TaskUpdate
		task  *api.Task
		old   *models.Task
		model *models.Task
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if old, err = s.store.RetrieveTask(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Task)
	}

	if err = c.BindJSON(&in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task data")
	}

	// The task route is not nested under an agent, so use the task's owner.
	agentID := old.AgentID.String()
	taskID := old.ID.String()
	if c.Request.Method == http.MethodPut {
		task, err = operations.PutTask(ctx, s.store, agentID, taskID, in)
	} else {
		task, err = operations.PatchTask(ctx, s.store, agentID, taskID, in)
	}
	if err != nil {
		return s.taskOperationError(err, "could not validate task data")
	}

	if model, err = task.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process task data")
	}
	s.UpdateTaskSession(c, model)

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		if htmx.RedirectOnSlugChange(c, old.Slug, task.Slug, "/tasks/"+task.Slug) {
			return nil
		}
		htmx.TriggerUpdateEvent(c, resource.Task)
		return nil
	}

	c.JSON(http.StatusOK, task)
	return nil
}

// taskOperationError maps validation failures to 422 and delegates other errors to the standard store error response.
func (s *Server) taskOperationError(err error, message string) *errors.HTTPError {
	var validationErrors validation.Errors
	if errors.As(err, &validationErrors) {
		return api.Error(http.StatusUnprocessableEntity, err, message)
	}
	return s.ReplyStoreError(err, resource.Task)
}

func (s *Server) DeleteTask(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id  any
		err error
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteTask(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Task)
	}

	// Telemetry metric
	telemetry.DecrTasksCounter(ctx, telemetry.UserAttributes(c)...)

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, resource.Task) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

//============================================================================
// Task and Deployment
//============================================================================

func (s *Server) RetrieveTaskUsage(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	// var (
	// 	out *api.TaskTraffic
	// )

	out := &api.TaskTraffic{}
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/traffic.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// Returns a list of all environments and the highest active release deployed to
// each environment.
func (s *Server) RetrieveTaskDeployment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		taskID any
		envs   []*models.Environment
		out    *api.TaskEnvironments
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	out = &api.TaskEnvironments{}
	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		var (
			task  *models.Task
			agent *models.Agent
		)
		if task, err = tx.RetrieveTask(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}
		if agent, err = tx.RetrieveAgent(task.AgentID); err != nil {
			return s.ReplyStoreError(err, resource.Agent)
		}

		if envs, err = tx.MaterializeEnvironments(filter.OrderBy("name")); err != nil {
			return s.ReplyStoreError(err, resource.Environment)
		}

		out.Environments = make([]*api.TaskDeploymentInfo, 0, len(envs))
		for _, env := range envs {
			var release *models.Release
			if release, err = tx.LatestRelease(taskID, env.ID); err != nil {
				if !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, tidal.ErrNotFound) {
					return s.ReplyStoreError(err, resource.Release)
				}
				release = nil
			} else if err = attachReleaseAssociations(tx, release); err != nil {
				return s.ReplyStoreError(err, resource.Release)
			}

			info := api.NewTaskDeploymentInfo(env, release)
			if release != nil {
				info.Endpoint = endpoints.HorizonRoute{
					Environment: env.Slug,
					AgentSlug:   agent.Slug,
					AgentID:     agent.ID,
					TaskSlug:    task.Slug,
					TaskID:      task.ID,
				}.URL()
			}
			out.Environments = append(out.Environments, info)
		}

		return nil
	}); err != nil {
		return s.ReplyHTTPError(err, resource.Task)
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/deploy.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}
