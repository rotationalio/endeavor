package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/tokens"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	experimentsListTemplate    = "studio/experiments/partials/list.html"
	experimentsOptionsTemplate = "studio/experiments/partials/options.html"
)

// Lists all experiments for the task defined by the URL path component.
func (s *Server) ListExperiments(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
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
			filter := in.Filter(DefaultListOrder).And("task_id", filter.Eq, taskULID)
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
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})
		return nil
	}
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
		claims     *auth.Claims
		userID     ulid.ULID
	)

	// Parse the task ID from the URL parameters
	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	// Retrieve the claims from the request context.
	if claims, err = auth.GetClaims(c); err != nil {
		return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	// Only user and API key subjects are allowed
	switch claims.SubjectType() {
	case auth.SubjectUser:
		if _, userID, err = claims.SubjectID(); err != nil {
			return api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
		}
	case auth.SubjectAPIKey:
	default:
		return api.Error(http.StatusForbidden, errors.ErrWrongSubjectType, "unsupported auth subject for experiment creation")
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
		if _, err = tx.CreateExperiment(experiment); err != nil {
			return err
		}

		// If this is a user, create a review for the experiment.
		if !userID.IsZero() {
			if _, err = tx.CreateReview(&models.Review{
				ExperimentID: experiment.ID,
				UserID:       userID,
				Status:       enum.ReviewStatusInvited,
			}); err != nil {
				return err
			}
		}

		// If there are capabilities, reconcile them with the database.
		if in.Capabilities != nil {
			var capabilities models.ExperimentCapabilities
			if capabilities, err = tx.ReconcileExperimentCapabilities(experiment.ID, *experiment.Capabilities); err != nil {
				return err
			}
			experiment.Capabilities = &capabilities
		}

		// If the experiment is marked as ready, check if it can be run. If not,
		// rollback the transaction and return an error. Note: readiness must be done
		// in the database layer, not the API layer.
		if experiment.Status == enum.ExperimentStatusReady {
			if err = tx.ExperimentReady(experiment.ID); err != nil {
				var modalityMismatch errors.ModalityMismatchError
				if errors.As(err, &modalityMismatch) {
					return api.Error(http.StatusUnprocessableEntity, modalityMismatch, "")
				}
				var notReady errors.ExperimentNotReady
				if errors.As(err, &notReady) {
					return api.Error(http.StatusUnprocessableEntity, notReady, "experiment is not ready to be executed")
				}
				return err
			}

			// Perform preflight check to ensure the experiment can be run.
			if err = gyro.ExperimentPreflight(ctx, tx, experiment); err != nil {
				var notReady errors.ExperimentNotReady
				if errors.As(err, &notReady) {
					return api.Error(http.StatusUnprocessableEntity, notReady, notReady.Error())
				} else {
					return api.Error(http.StatusInternalServerError, err, "could not run experiment")
				}
			}
		}

		return nil
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.Experiment)
		}
	}

	telemetry.IncrExperimentsCounter(ctx, telemetry.UserAttributes(c)...)

	// Schedule the experiment to run if it is marked as ready.
	if experiment.Status == enum.ExperimentStatusReady {
		if _, err = daikon.Enqueue(ctx, &gyro.EnqueueExperiment{ExperimentID: experiment.ID, EnqueueAll: true}); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not schedule experiment to run")
		}
	}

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
	experimentDetailTemplate     = "studio/experiments/partials/single.html"
	experimentEditTemplate       = "studio/experiments/partials/draft.html"
	experimentEditFormTemplate   = "studio/experiments/forms/edit.html"
	experimentDeleteTemplate     = "components/modals/delete.html"
	experimentStatusTemplate     = "studio/experiments/components/status_indicators.html"
	experimentStatusPollTemplate = "studio/experiments/components/status.html"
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

		if htmlName == experimentDetailTemplate {
			var deployState models.ExperimentDeployState
			if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
				deployState, terr = tx.ExperimentDeployState(experiment.ID)
				return terr
			}); err != nil {
				return s.ReplyStoreError(err, resource.Release)
			}
			if deployState.Live && !deployState.LiveReleaseID.IsZero() {
				data["ExperimentLiveReleaseID"] = deployState.LiveReleaseID.String()
			}
			if !deployState.Live && !deployState.RedeployReleaseID.IsZero() {
				data["ExperimentRedeployReleaseID"] = deployState.RedeployReleaseID.String()
			}
		}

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

// ExperimentStatus is an HTMX-only endpoint that renders a status fragment for an
// experiment. While the experiment is ready or active the response is 200 so
// hx-trigger="every …" keeps polling. StatusCancelPolling (286) is returned to
// stop polling per the HTMX docs, and experiment-updated is triggered so the
// detail page can refresh generations and stats.
func (s *Server) ExperimentStatus(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id         any
		err        error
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
	statusCode := http.StatusOK
	if !experimentStatusIsPolling(out.Status) {
		statusCode = htmx.StatusCancelPolling
		c.Header(htmx.HXTrigger, "experiment-updated")
	}

	c.HTML(statusCode, experimentStatusPollTemplate, scene.New(c).WithAPIData(out))
	return nil
}

// experimentStatusIsPolling reports whether the status poller should keep
// issuing requests for the experiment status.
func experimentStatusIsPolling(status enum.ExperimentStatus) bool {
	switch status {
	case enum.ExperimentStatusReady, enum.ExperimentStatusActive:
		return true
	default:
		return false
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
		err             error
		id              any
		in              *api.Experiment
		patch           *api.ExperimentPatch
		experiment      *models.Experiment
		oldSlug         string
		previousStatus  enum.ExperimentStatus
		hasCapabilities bool
		shouldSchedule  bool
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Experiment, id))

	// PUT requests replace the experiment, while PATCH requests only update the fields
	// included in the request body.
	switch c.Request.Method {
	case http.MethodPut:
		in = &api.Experiment{}
		if err = c.BindJSON(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse experiment data")
		}
	case http.MethodPatch:
		patch = &api.ExperimentPatch{}
		if err = c.BindJSON(patch); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse experiment patch")
		}
	default:
		return api.Error(http.StatusMethodNotAllowed, ErrNotAllowed, "method not allowed")
	}

	// Must start the transaction before validating the experiment data as the
	// current experiment state from the database is needed to determine what fields
	// can be updated or not.
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		// Retrieve the current experiment from the database.
		if experiment, err = tx.RetrieveExperiment(id); err != nil {
			return err
		}

		// Capture before PUT/PATCH replaces or mutates the model.
		oldSlug = experiment.Slug
		previousStatus = experiment.Status

		// Do not allow PUT updates to experiments that are not in a draft state.
		if experiment.Status != enum.ExperimentStatusDraft && c.Request.Method == http.MethodPut {
			return api.Error(http.StatusBadRequest, errors.ErrImmutableExperiment, "experiments in non-draft state can only be updated via PATCH requests")
		}

		// Perform PUT or PATCH semantics to the experiment.
		switch c.Request.Method {
		case http.MethodPut:
			// Provide the current experiment status to the validator.
			if err = in.Validate(c.Request.Method); err != nil {
				return api.Error(http.StatusUnprocessableEntity, err, "could not validate experiment data")
			}

			// Overwrite the experiment with the data from the request body.
			if experiment, err = in.Model(); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not process experiment data")
			}

			// Ensure the experiment ID is set from the URL parameters before update.
			experiment.SetIdentifier(id)
			hasCapabilities = in.Capabilities != nil
		case http.MethodPatch:
			// Provide the current experiment status to the validator.
			if err = patch.ValidateForStatus(experiment.Status); err != nil {
				return api.Error(http.StatusUnprocessableEntity, err, "could not validate experiment patch")
			}

			// Patch the experiment with the data from the request body.
			// TODO: create a database patch method for better SQL performance.
			if err = patch.Patch(experiment); err != nil {
				return api.Error(http.StatusUnprocessableEntity, err, "could not patch experiment data")
			}
			hasCapabilities = patch.Capabilities != nil
		default:
			return api.Error(http.StatusMethodNotAllowed, ErrNotAllowed, "method not allowed")
		}

		// Apply the update to the experiment in the database.
		if err = tx.UpdateExperiment(experiment); err != nil {
			return err
		}

		// If there are capabilities, reconcile them with the database.
		if hasCapabilities {
			var capabilities models.ExperimentCapabilities
			if capabilities, err = tx.ReconcileExperimentCapabilities(experiment.ID, *experiment.Capabilities); err != nil {
				return err
			}
			experiment.Capabilities = &capabilities
		}

		// If the experiment is marked as ready, check if it can be run. If not,
		// rollback the transaction and return an error. Note: readiness must be done
		// in the database layer, not the API layer.
		if experiment.Status == enum.ExperimentStatusReady {
			if err = tx.ExperimentReady(experiment.ID); err != nil {
				var modalityMismatch errors.ModalityMismatchError
				if errors.As(err, &modalityMismatch) {
					return api.Error(http.StatusUnprocessableEntity, modalityMismatch, "")
				}
				var notReady errors.ExperimentNotReady
				if errors.As(err, &notReady) {
					return api.Error(http.StatusUnprocessableEntity, notReady, "experiment is not ready to be executed")
				}
				return err
			}

			if err = gyro.ExperimentPreflight(ctx, tx, experiment); err != nil {
				var notReady errors.ExperimentNotReady
				if errors.As(err, &notReady) {
					return api.Error(http.StatusUnprocessableEntity, notReady, notReady.Error())
				} else {
					return api.Error(http.StatusInternalServerError, err, "could not run experiment")
				}
			}
		}

		// Schedule on the first transition to ready.
		shouldSchedule = shouldScheduleExperiment(previousStatus, experiment.Status)

		// Commit the changes to the experiment.
		return nil
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.Experiment)
		}
	}

	// Schedule only when a draft experiment first transitions to ready.
	if shouldSchedule {
		if _, err = daikon.Enqueue(ctx, &gyro.EnqueueExperiment{ExperimentID: experiment.ID, EnqueueAll: true}); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not schedule experiment to run")
		}
	}

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		s.UpdateExperimentSession(c, experiment)

		redirectTo := "/experiments/" + experiment.Slug
		if experiment.Status == enum.ExperimentStatusDraft {
			redirectTo += "/edit"
		}

		// Assume that we will continue to edit the experiment after the Patch request
		if htmx.RedirectOnSlugChange(c, oldSlug, experiment.Slug, redirectTo) {
			return nil
		}

		// If we're no longer in draft state, redirect to the experiment detail view.
		// Check the previous status along with the current status to ensure edits to the name, description, or slug
		// do not result in a redirect unless a slug is changed, which is handled above.
		if previousStatus == enum.ExperimentStatusDraft && experiment.Status != enum.ExperimentStatusDraft {
			htmx.Redirect(c, http.StatusSeeOther, redirectTo)
			return nil
		}

		// Forms that target a section status indicator swap in the updated status. The
		// update event is set as a header so the form saved indicator still fires.
		if section, ok := experimentFormSection(c); ok {
			htmx.SetTriggerEvent(c, resource.Experiment, htmx.HTMXEventUpdated)
			c.HTML(http.StatusOK, experimentStatusTemplate, api.NewExperiment(experiment).FormStatusView(section))
			return nil
		}

		// Otherwise trigger the update event on the experiment form.
		if htmx.TriggerUpdateEvent(c, resource.Experiment) {
			return nil
		}
	}

	c.JSON(http.StatusOK, api.NewExperiment(experiment))
	return nil
}

// experimentFormSection returns the draft form section identified by the target of an
// HTMX request, e.g. a request targeting #model-selection-status updates the status of
// the "model-selection" section. Returns false when the request does not target a
// status indicator.
func experimentFormSection(c *gin.Context) (string, bool) {
	if section, ok := strings.CutSuffix(c.GetHeader(htmx.HXTarget), "-status"); ok && section != "" {
		return section, true
	}
	return "", false
}

// shouldScheduleExperiment reports whether an update first makes an experiment ready
// to run. Subsequent edits must not enqueue duplicate generation tasks.
func shouldScheduleExperiment(previous, current enum.ExperimentStatus) bool {
	return previous == enum.ExperimentStatusDraft && current == enum.ExperimentStatusReady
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
		userID   ulid.ULID
	)

	// Parse the experiment ID from the URL parameters
	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}
	if userID, herr = userFromClaims(c); herr != nil {
		return herr
	}

	trace.SpanFromContext(ctx).SetAttributes(attrs.Identifier(resource.Experiment, id))

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (terr error) {
		// Retrieve the original experiment from the database
		if original, terr = tx.RetrieveExperiment(id); terr != nil {
			return terr
		}

		// Create a new usage record for the cloned experiment.
		usage := &models.Usage{}
		if _, terr = tx.CreateUsage(usage); terr != nil {
			return terr
		}

		// Clone the original experiment, replacing fields as necessary.
		clone = original.Clone()
		clone.UsageID = ulid.NullULID{ULID: usage.ID}

		if _, terr = tx.CreateExperiment(clone); terr != nil {
			return terr
		}
		if _, terr = tx.CreateReview(&models.Review{
			ExperimentID: clone.ID,
			UserID:       userID,
			Status:       enum.ReviewStatusInvited,
		}); terr != nil {
			return terr
		}

		// Handle experiment associations by cloning those as well.
		listFilter := filter.Where("experiment_id", filter.Eq, original.ID)

		// Clone Test Cases (and remove associated generation)
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the test cases.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var testcases []*models.ExperimentTestCase
		if testcases, terr = tx.MaterializeExperimentTestCases(listFilter); terr != nil {
			return terr
		}

		for _, testcase := range testcases {
			if _, terr = tx.CreateExperimentTestCase(testcase.Clone(clone.ID)); terr != nil {
				return terr
			}
		}

		// Clone MCP Prompts
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the prompts.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var prompts []*models.ExperimentPrompt
		if prompts, terr = tx.MaterializeExperimentPrompts(listFilter); terr != nil {
			return terr
		}

		for _, prompt := range prompts {
			if _, terr = tx.CreateExperimentPrompt(prompt.Clone(clone.ID)); terr != nil {
				return err
			}
		}

		// Clone MCP Resources
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the resources.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var resources []*models.ExperimentResource
		if resources, terr = tx.MaterializeExperimentResources(listFilter); terr != nil {
			return terr
		}

		for _, resource := range resources {
			if _, terr = tx.CreateExperimentResource(resource.Clone(clone.ID)); terr != nil {
				return terr
			}
		}

		// Clone MCP Tools
		// NOTE: Keeping the cursor open while reusing the transaction can invalidate the
		// PostgreSQL connection. Materialize the rows before cloning the tools.
		// TODO: can this be made into a SQL query to avoid the extra round trips?
		var tools []*models.ExperimentTool
		if tools, terr = tx.MaterializeExperimentTools(listFilter); terr != nil {
			return terr
		}

		for _, tool := range tools {
			if _, terr = tx.CreateExperimentTool(tool.Clone(clone.ID)); terr != nil {
				return terr
			}
		}

		// Load experiment capability associations
		if terr = tx.LoadExperimentCapabilities(clone); terr != nil {
			return terr
		}

		return nil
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

// ExperimentTokenCount returns the total estimated input tokens for every
// selected test case after rendering the experiment's saved prompts.
func (s *Server) ExperimentTokenCount(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		experiment *models.Experiment
		testCases  []*models.ExperimentTestCase
		versions   []*models.TestCaseVersion
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		if experiment, err = tx.RetrieveExperiment(id); err != nil {
			return err
		}
		if testCases, err = tx.MaterializeExperimentTestCases(filter.Where("experiment_id", filter.Eq, experiment.ID)); err != nil {
			return err
		}

		versions = make([]*models.TestCaseVersion, 0, len(testCases))
		for _, testCase := range testCases {
			var version *models.TestCaseVersion
			if version, err = tx.RetrieveTestCaseVersion(testCase.TestCaseVersionID); err != nil {
				return err
			}
			versions = append(versions, version)
		}
		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	prompts, err := api.UnmarshalHorizon(experiment.Prompts)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not read experiment prompts")
	}

	renderer := experiment.Renderer
	if renderer == render.Unknown {
		// Draft experiments without a configured renderer use the Go templates
		// supplied by the prompt editor.
		renderer = render.Go
	}

	tokenCountResult := &api.TokenCountResult{}

	tokenCount, err := countExperimentPromptTokens(api.HorizonPrompts(prompts, renderer), versions)
	tokenCountResult.Count = tokenCount
	if err != nil {
		tokenCountResult.Error = err.Error()
	}

	c.HTML(http.StatusOK, "studio/experiments/partials/tokens.html", scene.New(c).WithAPIData(tokenCountResult))
	return nil
}

// countExperimentPromptTokens renders prompts for each selected test case and
// sums the token count of every rendered message.
func countExperimentPromptTokens(template templates.Templates, versions []*models.TestCaseVersion) (total int, err error) {
	for _, version := range versions {
		var input *task.Input
		if input, err = version.Horizon(); err != nil {
			return 0, err
		}

		var messages prompts.Prompts
		if messages, err = templates.Render(template, input.Context); err != nil {
			return 0, err
		}

		for _, message := range messages {
			var count int
			if count, err = tokens.TokenCount(message.Content); err != nil {
				return 0, err
			}
			total += count
		}
	}
	return total, nil
}

func (s *Server) ListExperimentComments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return s.listComments(func(ctx context.Context, c *gin.Context) (objectID ulid.ULID, objectType enum.ContentType, herr *errors.HTTPError) {
		if objectID, herr = ParseULID(c, "id"); herr != nil {
			return
		}
		return objectID, enum.ContentTypeExperiment, nil
	})(ctx, c)
}

func (s *Server) CreateExperimentComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return s.createComment(func(ctx context.Context, c *gin.Context) (objectID ulid.ULID, objectType enum.ContentType, herr *errors.HTTPError) {
		if objectID, herr = ParseULID(c, "id"); herr != nil {
			return
		}
		return objectID, enum.ContentTypeExperiment, nil
	})(ctx, c)
}

func (s *Server) UpdateExperimentComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	// Parse the comment ID from the URL parameters
	var id ulid.ULID
	if id, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	return s.updateComment(id)(ctx, c)
}

func (s *Server) DeleteExperimentComment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	// Parse the comment ID from the URL parameters
	var id ulid.ULID
	if id, herr = ParseULID(c, "commentID"); herr != nil {
		return herr
	}

	return s.deleteComment(id)(ctx, c)
}

// Updates the capabilities of an experiment, fully replacing any existing capabilities.
func (s *Server) UpdateExperimentCapabilities(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id           any
		err          error
		capabilities api.ExperimentCapabilities
		patcher      api.ExperimentPatch
		experiment   *models.Experiment
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = c.BindJSON(&capabilities); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse experiment capabilities")
	}
	// Only the capabilities are patched; all other fields are left unchanged.
	patcher = api.ExperimentPatch{Capabilities: &capabilities}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if experiment, err = tx.RetrieveExperiment(id); err != nil {
			return err
		}

		if err = patcher.Patch(experiment); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not patch experiment capabilities")
		}

		var canonical models.ExperimentCapabilities
		if canonical, err = tx.ReconcileExperimentCapabilities(experiment.ID, *experiment.Capabilities); err != nil {
			return err
		}
		experiment.Capabilities = &canonical

		return tx.UpdateExperiment(experiment)
	}); err != nil {
		switch e := err.(type) {
		case *errors.HTTPError:
			return e
		default:
			return s.ReplyStoreError(err, resource.Experiment)
		}
	}

	// Trigger the update event on the experiment form.
	if htmx.TriggerUpdateEvent(c, resource.Experiment) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

// RetrieveModelParameters is an HTMX only endpoint that returns the supported
// parameters for the experiment's configured model.
func (s *Server) RetrieveModelParameters(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		model      *models.Model
		experiment *models.Experiment
		out        api.ModelParameters
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		if experiment, err = tx.RetrieveExperiment(id); err != nil {
			return err
		}

		// Retrieve the supported model parameters
		if !experiment.ModelID.Valid {
			return nil
		}

		if model, err = tx.RetrieveModel(experiment.ModelID.ULID); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	if out, err = api.NewModelParameters(model, experiment); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not parse model parameters")
	}

	c.HTML(http.StatusOK, "studio/experiments/partials/parameters.html", scene.New(c).WithAPIData(out))
	return nil
}

//=============================================================================
// Horizon Archive
//=============================================================================

type exportExperimentsRequest struct {
	ExperimentIDs []string `json:"experiment_ids"`
}

// Exports the requested Experiments as a Horizon ZIP archive.
func (s *Server) ExportExperiments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		req exportExperimentsRequest
		err error
	)

	if err := c.ShouldBindJSON(&req); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse experiment export request")
	}
	if len(req.ExperimentIDs) == 0 {
		return api.Error(http.StatusUnprocessableEntity, errors.ErrMissingID, "at least one experiment ID is required")
	}

	ids := make([]ulid.ULID, 0, len(req.ExperimentIDs))
	for i, value := range req.ExperimentIDs {
		id, err := ulid.Parse(value)
		if err != nil {
			return api.Error(http.StatusUnprocessableEntity, fmt.Errorf("experiment_ids[%d]: %w", i, err), "could not parse experiment ID")
		}
		ids = append(ids, id)
	}

	export := &store.ExperimentExporter{}
	if err = export.AddExperimentIDs(ctx, s.store, ids); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	tmpFile := filepath.Join(os.TempDir(), "endeavor-horizon-"+ulid.Make().String()+".zip")
	defer os.Remove(tmpFile)

	output, err := archive.Open(tmpFile, archive.ModeWrite)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not create Horizon archive")
	}

	if err = task.Transfer(export, output); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not export Horizon archive")
	}

	if err = output.Close(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not close Horizon archive")
	}

	input, err := os.Open(tmpFile)
	if err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not open Horizon archive")
	}
	defer input.Close()

	filename := path.Base(strings.TrimSpace(c.Param("filename")))
	if filename == "." || filename == "/" || filename == "" {
		filename = fmt.Sprintf("horizon_%s.zip", time.Now().Format("20060102_150405"))
	}
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", contentDispositionAttachment(filename))
	if _, err = io.Copy(c.Writer, input); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not write Horizon archive response")
	}
	return nil
}

const experimentHorizonOptionsTemplate = "studio/experiments/partials/horizon_options.html"

type experimentHorizonOption struct {
	ID   ulid.ULID
	Name string
}

// Renders the exportable Experiments that match the supplied filters and are in
// a final status.
func (s *Server) ListExperimentHorizonOptions(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	query := &api.ExperimentListQuery{}
	if err := c.ShouldBindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse experiment export query")
	}

	if len(query.AgentIDs) > 0 {
		tasks, err := s.store.ListTasks(ctx, filter.Where("agent_id", filter.In, query.AgentIDs))
		if err != nil {
			return s.ReplyStoreError(err, resource.Experiment)
		}
		for _, task := range tasks {
			if task != nil {
				query.TaskIDs = append(query.TaskIDs, task.ID)
			}
		}
	}

	// With this status AND, we only allow review and completed statuses in
	// addition to any filtering that the user wants; if the user asks for
	// other status filters then this may result in zero experiments being
	// returned.
	experimentFilter := query.Filter(DefaultListOrder)
	experimentFilter = experimentFilter.And("status", filter.In, []enum.ExperimentStatus{
		enum.ExperimentStatusReview,
		enum.ExperimentStatusCompleted,
	})

	experiments, err := s.store.ListExperiments(ctx, experimentFilter)
	if err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	data := make([]experimentHorizonOption, 0, len(experiments))
	for _, experiment := range experiments {
		if experiment != nil {
			data = append(data, experimentHorizonOption{ID: experiment.ID, Name: experiment.Name})
		}
	}
	c.HTML(http.StatusOK, experimentHorizonOptionsTemplate, scene.New(c).WithAPIData(data))
	return nil
}
