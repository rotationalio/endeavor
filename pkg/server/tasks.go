package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//============================================================================
// Task Management
//============================================================================

const (
	tasksListTemplate           = "studio/tasks/partials/list.html"
	generationsTasksTemplate = "studio/generations/partials/tasks.html"
)

func (s *Server) ListTasks(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err        error
			in         *api.TaskListQuery
			out        *api.TaskList
			tasks      []*models.Task
			agentID    any
			generationID ulid.ULID
		)

		// Parse the task list query
		in = &api.TaskListQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse task list query")
		}

		// Agent-scoped routes use the path ID. Other callers, such as the
		// generation test case modal, provide the agent ID as a query value
		// because the path ID is the generation ID.
		if in.AgentID.IsZero() {
			if agentID, herr = ParseIdentifier(c, "id"); herr != nil {
				return herr
			}
		} else {
			agentID = in.AgentID
		}

		// Set the agent ID on the span
		trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Agent, agentID))

		if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
			var agentULID ulid.ULID
			if agentULID, err = tx.AgentExists(agentID); err != nil {
				return err
			}

			taskFilter := in.Filter(DefaultListOrder).And("agent_id", filter.Eq, agentULID)
			if !in.AgentID.IsZero() {
				if generationID, err = ulid.Parse(c.Param("id")); err != nil {
					return api.Error(http.StatusNotFound, err, "unknown generation id")
				}
			}
			if cursor, err := tx.ListTasks(taskFilter); err != nil {
				return err
			} else {
				if tasks, err = cursor.List(); err != nil {
					return err
				}
			}

			// Do not offer tasks that already contain a test case generated
			// from this generation in the conversion modal.
			if !generationID.IsZero() && len(tasks) > 0 {
				var versionCursor tidal.Cursor[*models.TestCaseVersion]
				if versionCursor, err = tx.ListTestCaseVersions(filter.Where("generation_id", filter.Eq, generationID)); err != nil {
					return err
				}
				versions, listErr := versionCursor.List()
				versionCursor.CloseRows()
				if listErr != nil {
					return listErr
				}

				generatedTestCaseIDs := make([]ulid.ULID, 0, len(versions))
				for _, version := range versions {
					generatedTestCaseIDs = append(generatedTestCaseIDs, version.TestCaseID)
				}
				if len(generatedTestCaseIDs) > 0 {
					var taskCaseCursor tidal.Cursor[*models.TaskTestCase]
					if taskCaseCursor, err = tx.ListTaskTestCases(filter.Where("test_case_id", filter.In, generatedTestCaseIDs)); err != nil {
						return err
					}
					taskCases, listErr := taskCaseCursor.List()
					taskCaseCursor.CloseRows()
					if listErr != nil {
						return listErr
					}

					existingTaskIDs := make(map[ulid.ULID]struct{}, len(taskCases))
					for _, taskCase := range taskCases {
						existingTaskIDs[taskCase.TaskID] = struct{}{}
					}

					filteredTasks := tasks[:0]
					for _, task := range tasks {
						if _, exists := existingTaskIDs[task.ID]; !exists {
							filteredTasks = append(filteredTasks, task)
						}
					}
					tasks = filteredTasks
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
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})
		return nil
	}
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
			data["HasDeployableExperiments"] = len(deployable) > 0
			if c.Query("tab") == "deployment" {
				data["ActiveTaskTab"] = "deployment"
			}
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
