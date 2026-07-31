package server

import (
	"context"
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
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Lists all experiments for the task defined by the URL path component.
func (s *Server) ListExperiments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		taskID      any
		taskULID    ulid.ULID
		in          *api.ExperimentListQuery
		out         *api.ExperimentList
		experiments []*models.Experiment
	)

	// Parse the task ID from the URL parameters
	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Set the task ID on the span
	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Task, taskID))

	// Parse the experiment list query
	in = &api.ExperimentListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse experiment list query")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		// Check that the task exists and fetch the ULID.
		if taskULID, err = tx.TaskExists(taskID); err != nil {
			return err
		}

		// Fetch the list of experiments from the database.
		filter := in.Filter(DefaultListOrder).Where("task_id", filter.Eq, taskULID)
		if cursor, err := tx.ListExperiments(filter); err != nil {
			return err
		} else {
			if experiments, err = cursor.List(); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	// Set the task ID on the session to ensure that when a user selects an experiment
	// from the experiments list view that the session is updated with the correct task ID.
	// TODO: BindStudioSession should take either a ULID or a slug.
	s.BindStudioSession(c, StudioViewTask(taskULID))

	out = api.NewExperimentList(experiments, &in.PageQuery)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// TODO: Remove if added during generations changes.
func (s *Server) ListExperimentGenerations(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	out := &api.GenerationList{}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/generations/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// Creates a new experiment for the task defined by the URL path component.
// Nothing needs be posted to CreateExperiment, if nothing is posted, then a draft
// experiment with a generated default name will be created. If experiment is created
// in a "ready" status (e.g. then the experiment should be executed). It is validated
// that it is ready for execution before it is created.
func (s *Server) CreateExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		in         *api.Experiment
		experiment *models.Experiment
		taskID     any
	)

	// Parse the task ID from the URL parameters
	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Set the task ID on the span
	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Task, taskID))

	// Parse the experiment data from the request body
	in = &api.Experiment{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse experiment data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate experiment data")
	}

	if experiment, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process experiment data")
	}

	// If the experiment is not marked as ready, mark it as draft.
	if experiment.Status != enum.ExperimentStatusReady {
		experiment.Status = enum.ExperimentStatusDraft
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if experiment.TaskID, err = tx.TaskExists(taskID); err != nil {
			return err
		}

		// If the experiment doesn't have a name, generate a default name from the task.
		if experiment.Name == "" {
			if experiment.Name, err = tx.NextExperimentName(taskID); err != nil {
				return err
			}
		}

		// TODO: need to handle ErrDBReference for Model slugs/IDs.
		_, err = tx.CreateExperiment(experiment)
		return err

		// TODO: if the experiment is marked as ready, check if it can be run. If not,
		// rollback the transaction and return an error. Note: readiness must be done
		// in the database layer, not the API layer.
	}); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	telemetry.IncrExperimentsCounter(ctx, telemetry.UserAttributes(c)...)

	// TODO: schedule the experiment to run if it is marked as ready.

	// Depending on the state of the experiment, redirect to the appropriate view.
	if htmx.IsHTMXRequest(c) {
		if experiment.Status == enum.ExperimentStatusDraft {
			htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.ID.String()+"/edit?created=1")
			return nil
		}
		htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.Slug)
		return nil
	}

	// Return a JSON response for the created experiment.
	c.JSON(http.StatusCreated, api.NewExperiment(experiment))
	return nil
}

const (
	experimentDetailTemplate = "studio/experiments/partials/single.html"
	experimentEditTemplate   = "studio/experiments/partials/draft.html"
	experimentDeleteTemplate = "components/modals/delete.html"
)

func (s *Server) RetrieveExperiment(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err        error
			id         any
			experiment *models.Experiment
			out        *api.Experiment
		)

		if id, herr = ParseIdentifier(c, "id"); herr != nil {
			return herr
		}

		trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Experiment, id))

		if experiment, err = s.store.RetrieveExperiment(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}

		out = api.NewExperiment(experiment)
		data := scene.New(c).WithResource(resource.Experiment, out.Name, out.URL(true)).WithAPIData(out)

		// Add the agent created date to the data to display in the experiment form.
		if htmx.IsHTMXRequest(c) && htmlName == experimentEditTemplate {
			if session := scene.GetSession(c); session != nil && session.AgentID != nil {
				if agent, err := s.store.RetrieveAgent(ctx, *session.AgentID); err == nil {
					data["AgentCreated"] = agent.Created.Time().Local().Format("Jan 02, 2006 15:04")
				}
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

// Updates to the experiment can happen on both PUT and PATCH requests. For PUT requests,
// if the experiment is not in a draft state, then a 400 error is returned. For PATCH
// requests, if the experiment is in a draft state, then any fields can be changed,
// including changing the status to "ready", which will trigger the experiment to be
// executed. In any other state, only a subset of editable fields such as the name,
// slug, and description can be changed via a PATCH request.
func (s *Server) UpdateExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		in         *api.Experiment
		experiment *models.Experiment
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Experiment, id))

	in = &api.Experiment{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse experiment data")
	}

	// Must start the transaction before validating the experiment data as the
	// current experiment state from the database is needed to determine what fields
	// can be updated or not.
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Retrieve the current experiment from the database.
		// TODO: only retrieve the experiment ID and status from the database, not the entire experiment.
		if experiment, err = tx.RetrieveExperiment(id); err != nil {
			return err
		}

		// Do not allow PUT updates to experiments that are not in a draft state.
		if experiment.Status != enum.ExperimentStatusDraft && c.Request.Method == http.MethodPut {
			return api.Error(http.StatusBadRequest, errors.ErrImmutableExperiment, "experiments in non-draft state can only be updated via PATCH requests")
		}

		// Provide the current experiment status to the validator.
		if err = in.ValidateForStatus(c.Request.Method, experiment.Status); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate experiment data")
		}

		// Perform PUT or PATCH semantics to the experiment.
		switch c.Request.Method {
		case http.MethodPut:
			// Overwrite the experiment with the data from the request body.
			if experiment, err = in.Model(); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not process experiment data")
			}

			// Ensure the experiment ID is set from the URL parameters before update.
			experiment.SetIdentifier(id)
		case http.MethodPatch:
			// Patch the experiment with the data from the request body.
			// TODO: create a database patch method for better SQL performance.
			if err = in.Patch(experiment); err != nil {
				return api.Error(http.StatusUnprocessableEntity, err, "could not patch experiment data")
			}
		default:
			return api.Error(http.StatusMethodNotAllowed, ErrNotAllowed, "method not allowed")
		}

		// Apply the update to the experiment in the database.
		return tx.UpdateExperiment(experiment)

		// TODO: if the experiment is marked as ready, check if it can be run. If not,
		// rollback the transaction and return an error. Note: readiness must be done
		// in the database layer, not the API layer.
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.Experiment)
		}
	}

	// TODO: schedule the experiment to run if it is marked as ready.

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		// If we're no longer in draft state, redirect to the experiment detail view.
		if experiment.Status != enum.ExperimentStatusDraft {
			htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.Slug)
			return nil
		}

		// Otherwise trigger the update event on the experiment form.
		// TODO: if the slug has changed do we need to perform a redirect to the new slug?
		if htmx.TriggerUpdateEvent(c, resource.Experiment) {
			return nil
		}
	}

	c.JSON(http.StatusOK, api.NewExperiment(experiment))
	return nil
}

func (s *Server) DeleteExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id  any
		err error
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteExperiment(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	telemetry.DecrExperimentsCounter(ctx, telemetry.UserAttributes(c)...)

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, resource.Experiment) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

func (s *Server) CloneExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		id       any
		original *models.Experiment
		clone    *models.Experiment
	)

	// Parse the experiment ID from the URL parameters
	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Experiment, id))

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Retrieve the original experiment from the database
		if original, err = tx.RetrieveExperiment(id); err != nil {
			return err
		}

		// Create a new usage record for the cloned experiment.
		usage := &models.Usage{}
		if _, err = tx.CreateUsage(usage); err != nil {
			return err
		}

		// Clone the original experiment, replacing fields as necessary.
		clone = original.Clone()
		clone.UsageID = ulid.NullULID{ULID: usage.ID}
		_, err = tx.CreateExperiment(clone)

		// Handle experiment associations by cloning those as well.
		listFilter := &filter.Filter{}
		listFilter = listFilter.Where("experiment_id", filter.Eq, original.ID)

		// Clone Test Cases (and remove associated generation)
		if cursor, err := tx.ListExperimentTestCases(listFilter); err != nil {
			return err
		} else {
			defer cursor.CloseRows()
			for cursor.Next() {
				var testcase *models.ExperimentTestCase
				if testcase, err = cursor.Model(); err != nil {
					return err
				}

				if _, err = tx.CreateExperimentTestCase(testcase.Clone(clone.ID)); err != nil {
					return err
				}
			}
		}

		// Clone MCP Prompts
		if cursor, err := tx.ListExperimentPrompts(listFilter); err != nil {
			return err
		} else {
			defer cursor.CloseRows()
			for cursor.Next() {
				var prompt *models.ExperimentPrompt
				if prompt, err = cursor.Model(); err != nil {
					return err
				}

				if _, err = tx.CreateExperimentPrompt(prompt.Clone(clone.ID)); err != nil {
					return err
				}
			}
		}

		// Clone MCP Resources
		if cursor, err := tx.ListExperimentResources(listFilter); err != nil {
			return err
		} else {
			defer cursor.CloseRows()
			for cursor.Next() {
				var resource *models.ExperimentResource
				if resource, err = cursor.Model(); err != nil {
					return err
				}

				if _, err = tx.CreateExperimentResource(resource.Clone(clone.ID)); err != nil {
					return err
				}
			}
		}

		// Clone MCP Tools
		if cursor, err := tx.ListExperimentTools(listFilter); err != nil {
			return err
		} else {
			defer cursor.CloseRows()
			for cursor.Next() {
				var tool *models.ExperimentTool
				if tool, err = cursor.Model(); err != nil {
					return err
				}

				if _, err = tx.CreateExperimentTool(tool.Clone(clone.ID)); err != nil {
					return err
				}
			}
		}

		return err
	}); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+clone.ID.String()+"/edit")
		return nil
	}

	c.JSON(http.StatusCreated, api.NewExperiment(clone))
	return nil
}

func (s *Server) ExperimentScores(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return api.Error(http.StatusNotImplemented, nil, "not implemented yet")
}

func (s *Server) ListExperimentComments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		experimentID ulid.ULID
		comments     []*models.Comment
		out          *api.CommentList
	)

	if experimentID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	in := &api.CommentListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse comment list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not validate comment list query")
	}

	filter := in.Filter(DefaultListOrder).Where("object_id", filter.Eq, experimentID)
	if comments, err = s.store.ListComments(ctx, filter); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	out = api.NewCommentList(comments, &in.PageQuery)
	data := scene.New(c).WithAPIData(out)
	data["Title"] = "Comments"

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "components/comments/list.html",
		HTMLData: data,
	})
	return nil
}

func (s *Server) CreateExperimentComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		userID       ulid.ULID
		claims       *auth.Claims
		subjectType  auth.SubjectType
		experimentID ulid.ULID
		comment      *models.Comment
	)

	if experimentID, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Get the authentication claims to determine the user identity.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Get the user ID from the claims. If no ID is specified or the subject type is
	// not a user (e.g. an API Key) then return an unauthorized error.
	if subjectType, userID, err = claims.SubjectID(); err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	in := &api.Comment{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse comment data")
	}

	in.User = &api.User{
		DTO: api.DTO{
			ID: userID,
		},
	}
	in.ObjectID = experimentID
	in.ObjectType = enum.ContentTypeExperiment
	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate comment data")
	}

	if comment, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process comment data")
	}

	if err = s.store.CreateComment(ctx, comment); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.Comment)
		return nil
	}

	c.JSON(http.StatusCreated, api.NewComment(comment))
	return nil
}

func (s *Server) UpdateExperimentComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err       error
		commentID ulid.ULID
		comment   *models.Comment
	)

	if commentID, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	if comment, err = s.store.RetrieveComment(ctx, commentID); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.Comment)
		return nil
	}

	c.JSON(http.StatusOK, api.NewComment(comment))
	return nil
}

func (s *Server) DeleteExperimentComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err       error
		commentID ulid.ULID
	)

	if commentID, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	if err = s.store.DeleteComment(ctx, commentID); err != nil {
		return s.ReplyStoreError(err, resource.Comment)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerDeleteEvent(c, resource.Comment)
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}
