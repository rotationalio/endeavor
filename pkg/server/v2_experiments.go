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
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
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

	if err = s.storev2.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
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

	if err = in.Validate(true); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate experiment data")
	}

	if experiment, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process experiment data")
	}

	// If the experiment is not marked as ready, mark it as draft.
	if experiment.Status != enum.ExperimentStatusReady {
		experiment.Status = enum.ExperimentStatusDraft
	}

	if err = s.storev2.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if experiment.TaskID, err = tx.TaskExists(taskID); err != nil {
			return err
		}

		// TODO: need to handle ErrDBReference for Model slugs/IDs.
		_, err = tx.CreateExperiment(experiment)
		return err
	}); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	telemetry.IncrExperimentsCounter(ctx, telemetry.UserAttributes(c)...)

	// TODO: schedule the experiment to run if it is marked as ready.

	// Depending on the state of the experiment, redirect to the appropriate view.
	if htmx.IsHTMXRequest(c) {
		if experiment.Status == enum.ExperimentStatusDraft {
			htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.Slug+"/edit?created=1")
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

		if experiment, err = s.storev2.RetrieveExperiment(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}

		out = api.NewExperiment(experiment)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Experiment, out.Name, out.URL(true)).WithAPIData(out),
		})
		return nil
	}
}

// TODO: this endpoint should only allow updates to experiment metadata if not in a draft state.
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

	if err = in.Validate(false); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate experiment data")
	}

	if experiment, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process experiment data")
	}

	// Ensure the experiment ID is set from the URL parameters and update
	experiment.SetIdentifier(id)
	if err = s.storev2.UpdateExperiment(ctx, experiment); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	// TODO: schedule the experiment to run if it is marked as ready.

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		// If we're running the experiment, redirect to the experiment detail view.
		if experiment.Status == enum.ExperimentStatusReady {
			htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.Slug)
			return nil
		}

		// Otherwise trigger the update event on the experiment form.
		if htmx.TriggerUpdateEvent(c, htmx.HTMXExperiment) {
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

	if err = s.storev2.DeleteExperiment(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	telemetry.DecrExperimentsCounter(ctx, telemetry.UserAttributes(c)...)

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXExperiment) {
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

	if err = s.storev2.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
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
			defer cursor.Close()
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
			defer cursor.Close()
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
			defer cursor.Close()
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
			defer cursor.Close()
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
