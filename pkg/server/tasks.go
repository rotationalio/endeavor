package server

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//============================================================================
// Task Management
//============================================================================

func (s *Server) ListTasks(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		in      *api.TaskListQuery
		out     *api.TaskList
		tasks   []*models.Task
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

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		var agentULID ulid.ULID
		if agentULID, err = tx.AgentExists(agentID); err != nil {
			return err
		}

		filter := in.Filter(DefaultListOrder).Where("agent_id", filter.Eq, agentULID)
		if cursor, err := tx.ListTasks(filter); err != nil {
			return err
		} else {
			if tasks, err = cursor.List(); err != nil {
				return err
			}
		}

		// A task's lifecycle status may lag behind its deployment associations.
		// Reflect active deployments in the list status used by the Agent Detail page.
		for _, task := range tasks {
			var deployed bool
			if err = tx.QueryRow(`
				SELECT EXISTS (
					SELECT 1
					FROM task_versions tv
					JOIN deployed_tasks dt ON dt.task_version_id = tv.id
					WHERE tv.task_id = :task_id AND NOT dt.is_deprecated
				)
			`, sql.Named("task_id", task.ID)).Scan(&deployed); err != nil {
				return err
			}
			if deployed {
				task.Status = enum.TaskStateDeployed
			}
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Task)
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

func (s *Server) CreateTask(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		in      *api.Task
		task    *models.Task
		agentID any
	)

	// Parse the agent ID from the URL parameters
	if agentID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Set the agentID on the span
	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Agent, agentID))

	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate task data")
	}

	if task, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process task data")
	}

	// Associate the task with the agent and create the task in the database
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if task.AgentID, err = tx.AgentExists(agentID); err != nil {
			return err
		}

		_, err = tx.CreateTask(task)
		return err
	}); err != nil {
		return s.ReplyStoreError(err, resource.Task)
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
	c.JSON(http.StatusCreated, api.NewTask(task))
	return nil
}

const (
	taskDetailTemplate        = "studio/tasks/partials/single.html"
	taskVersionDetailTemplate = "studio/tasks/partials/version.html"
	taskEditTemplate          = "studio/tasks/forms/edit.html"
	taskDeleteTemplate        = "components/modals/delete.html"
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

		// NOTE: the handling for the delete modal is handled the same way as edit.
		out = api.NewTask(task)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Task, out.Name, out.URL(true)).WithAPIData(out),
		})
		return nil
	}
}

func (s *Server) UpdateTask(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err  error
		id   any
		in   *api.Task
		task *models.Task
		old  *models.Task
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if old, err = s.store.RetrieveTask(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Task)
	}

	in = &api.Task{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate task data")
	}

	if task, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process task data")
	}

	// Ensure the model ID is set from the URL parameters and update
	task.SetIdentifier(id)
	if err = s.store.UpdateTask(ctx, task); err != nil {
		return s.ReplyStoreError(err, resource.Task)
	}

	s.UpdateTaskSession(c, task)

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		if htmx.RedirectOnSlugChange(c, old.Slug, task.Slug, "/tasks/"+task.Slug) {
			return nil
		}
		htmx.TriggerUpdateEvent(c, resource.Task)
		return nil
	}

	c.JSON(http.StatusOK, api.NewTask(task))
	return nil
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

// Returns a list of all environments and the latest task version that is deployed to
// that environment along with the status information for the task version.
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
		if envs, err = tx.MaterializeEnvironments(filter.OrderBy("name")); err != nil {
			return s.ReplyStoreError(err, resource.Environment)
		}

		out.Environments = make([]*api.TaskDeployment, 0, len(envs))
		for _, env := range envs {
			// Retrieve the latest task version deployed to this environment.
			var deployed *models.DeployedTask
			if deployed, err = tx.LatestDeployedTask(taskID, env.ID); err != nil {
				if !errors.Is(err, errors.ErrNotFound) && !errors.Is(err, tidal.ErrNotFound) {
					return s.ReplyStoreError(err, resource.DeployedTask)
				}
			}

			info := api.NewTaskDeployment(env, deployed)
			out.Environments = append(out.Environments, info)
		}

		return nil
	}); err != nil {
		return err.(*errors.HTTPError)
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/deploy.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// Returns the version history of all created versions of a task.
func (s *Server) ListTaskVersions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		in       *api.TaskVersionListQuery
		taskID   any
		versions []*models.TaskVersion
		out      *api.TaskVersionList
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.TaskVersionListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task version list query")
	}

	if versions, err = s.store.ListVersionsForTask(ctx, taskID, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.TaskVersion)
	}

	out = api.NewTaskVersionList(versions, &in.PageQuery)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/tasks/partials/versions.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// To create a deployment, lists all experiments that are not associated with a
// task version along with the available environments to assign the task version to.
// NOTE: this is an HTMX only endpoint.
func (s *Server) ListTaskVersionsOptions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		taskID any
		envs   []*models.Environment
		exps   []*models.Experiment
		out    *api.TaskVersionsOptions
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	out = &api.TaskVersionsOptions{}
	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		// Collect all available environments for the task.
		if envs, err = tx.MaterializeEnvironments(filter.OrderBy("name")); err != nil {
			return s.ReplyStoreError(err, resource.Environment)
		}

		out.Environments = make([]*api.Environment, 0, len(envs))
		for _, env := range envs {
			out.Environments = append(out.Environments, api.NewEnvironment(env))
		}

		// Collect all experiments that are not associated with a task version.
		if exps, err = tx.NonDeployedExperiments(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}

		out.Experiments = make([]*api.Experiment, 0, len(exps))
		for _, exp := range exps {
			out.Experiments = append(out.Experiments, api.NewExperiment(exp))
		}

		return nil
	}); err != nil {
		return err.(*errors.HTTPError)
	}

	c.HTML(http.StatusOK, "studio/tasks/forms/deploy.html", scene.New(c).WithAPIData(out))
	return nil
}

// Creates a task version for a given task and experiment and deploys it to the specified environments.
func (s *Server) CreateTaskVersion(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err             error
		in              *api.TaskVersionForm
		taskID          any
		experimentID    any
		environmentsIDs []any
		version         *models.TaskVersion
	)

	// Parse the task ID from the URL parameters
	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Set the task ID on the span
	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Task, taskID))

	in = &api.TaskVersionForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse task version data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate task version data")
	}

	if experimentID, herr = in.ExperimentID(); herr != nil {
		return herr
	}

	if environmentsIDs, herr = in.EnvironmentsIDs(); herr != nil {
		return herr
	}

	// Create the task version and associations.
	version = in.Model()
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Get the task ID from the database.
		if version.TaskID, err = tx.TaskExists(taskID); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		// Get the experiment from the database.
		var experiment *models.Experiment
		if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}

		// TODO: convert the experiment to the horizon task.
		version.ExperimentID = ulid.NullULID{ULID: experiment.ID, Valid: !experiment.ID.IsZero()}
		version.Horizon = fields.JSONB([]byte(`{}`))

		// Create the task version in the database
		if _, err = tx.CreateTaskVersion(version); err != nil {
			return s.ReplyStoreError(err, resource.TaskVersion)
		}

		// Create the environment associations in the database
		// TODO: should these associations be created in the store?
		for _, environmentID := range environmentsIDs {
			assoc := &models.DeployedTask{
				TaskVersionID: version.ID,
				ProviderID:    ulid.NullULID{Valid: false},
				IsDeprecated:  false,
			}

			if assoc.EnvironmentID, err = tx.EnvironmentExists(environmentID); err != nil {
				return s.ReplyStoreError(err, resource.Environment)
			}

			if _, err = tx.CreateDeployedTask(assoc); err != nil {
				return s.ReplyStoreError(err, resource.TaskVersion)
			}
		}

		// A task with an active deployment moves into the deployed lifecycle state.
		var task *models.Task
		if task, err = tx.RetrieveTask(version.TaskID); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}
		task.Status = enum.TaskStateDeployed
		if err = tx.UpdateTask(task); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		return nil
	}); err != nil {
		return err.(*errors.HTTPError)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.TaskVersion)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewTaskVersion(version))
	return nil
}

// Retrieves a task version by its ID. NOTE: the taskID is not used in this endpoint.
func (s *Server) RetrieveTaskVersion(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err     error
			id      ulid.ULID
			version *models.TaskVersion
			out     *api.TaskVersion
		)

		if id, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}

		if version, err = s.store.RetrieveTaskVersion(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.TaskVersion)
		}

		out = api.NewTaskVersion(version)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.TaskVersion, out.Version.String(), out.URL(true)).WithAPIData(out),
		})

		return nil
	}
}

// Updates a task version by its ID. NOTE: the taskID is not used in this endpoint.
// TODO: this endpoint must be implemnted.
// NOTE: the complications are as follows, the experiment cannot be changed on update,
// but the environments can be added or removed, the version can be changed (so long
// as it is unique) and the task version can be deprecated in specific environments.
// This is a rather tricky endpoint to implement and will require a lot of careful thought.
func (s *Server) UpdateTaskVersion(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return api.Error(http.StatusNotImplemented, errors.ErrNotImplemented, "not implemented")
}

// Deletes a task version by its ID. NOTE: the taskID is not used in this endpoint.
func (s *Server) DeleteTaskVersion(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id      ulid.ULID
		err     error
		version *models.TaskVersion
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Capture the owning task before deleting the version so its lifecycle
		// state can be recalculated after its deployment associations cascade.
		if version, err = tx.RetrieveTaskVersion(id); err != nil {
			return err
		}

		if _, err = tx.DeleteTaskVersion(id); err != nil {
			return err
		}

		// A task is deployed only while it has at least one active deployment.
		// If this was its last version, restore its normal lifecycle state.
		var deployed bool
		if err = tx.QueryRow(`
			SELECT EXISTS (
				SELECT 1
				FROM task_versions tv
				JOIN deployed_tasks dt ON dt.task_version_id = tv.id
				WHERE tv.task_id = :task_id AND NOT dt.is_deprecated
			)
		`, sql.Named("task_id", version.TaskID)).Scan(&deployed); err != nil {
			return err
		}
		if !deployed {
			return tx.VerifyAndUpdateTaskState(version.TaskID)
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.TaskVersion)
	}

	if htmx.TriggerDeleteEvent(c, resource.TaskVersion) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}
