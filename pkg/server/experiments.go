package server

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/randstr"
)

func (s *Server) ListExperiments(c *gin.Context) {
	var (
		err    error
		taskID ulid.ULID
		page   *models.ExperimentPage
		cursor *models.ULIDCursor
		in     *api.ExperimentListQuery
		out    *api.ExperimentList
	)
	ctx, span, spanEnd := newSpan(c, "api.listExperiments")
	defer func() { spanEnd("listed experiments", err) }()

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("task.id", taskID)...)

	// Set the task ID on the session. This will ensure that when a user selects an experiment
	// from the experiments list view that the session is updated with the correct task ID.
	s.BindStudioSession(c, StudioViewTask(taskID))

	// Parse the list query
	in = &api.ExperimentListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of experiments from the store
	if page, err = s.store.ListExperiments(ctx, taskID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list experiments"))
		return
	}

	if out, err = api.NewExperimentList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiments list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

// TODO: Create listExperiments and call below.
func (s *Server) ListExperimentOptions(c *gin.Context) {
	var (
		err    error
		taskID ulid.ULID
		page   *models.ExperimentPage
		cursor *models.ULIDCursor
		in     *api.ExperimentListQuery
		out    *api.ExperimentList
	)
	ctx, span, spanEnd := newSpan(c, "api.listExperimentOptions")
	defer func() { spanEnd("listed experiments", err) }()

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("task.id", taskID)...)

	// Set the task ID on the session. This will ensure that when a user selects an experiment
	// from the experiments list view that the session is updated with the correct task ID.
	s.BindStudioSession(c, StudioViewTask(taskID))

	// Parse the list query
	in = &api.ExperimentListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of experiments from the store
	if page, err = s.store.ListExperiments(ctx, taskID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list experiments"))
		return
	}

	if out, err = api.NewExperimentList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiments list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/options.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateExperiment(c *gin.Context) {
	var (
		err        error
		taskID     ulid.ULID
		in         *api.Experiment
		experiment *models.Experiment
		out        *api.Experiment
	)
	ctx, span, spanEnd := newSpan(c, "api.createExperiment")
	defer func() { spanEnd("created experiment", err) }()

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("task.id", taskID)...)

	// Bind the request body to the experiment model
	in = &api.Experiment{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment data"))
		return
	}

	if err = in.Validate(c.Request.Method); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Create the experiment from the request model
	if experiment, err = in.Model(); err != nil {
		c.Error(fmt.Errorf("could not deserialize request into model: %w", err))
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}
	experiment.TaskID = taskID

	// Create the experiment in the store
	if err = s.store.CreateExperiment(ctx, experiment); err != nil {
		switch {
		case errors.Is(err, errors.ErrAlreadyExists):
			c.JSON(http.StatusConflict, api.Error("experiment already exists"))
		case errors.Is(err, errors.ErrDBReference):
			// TODO: We assume the error occurs on the LLM ID, but the error could also
			// originate from the Task ID constraint
			c.JSON(http.StatusNotFound, api.Error("LLM not found; could not create experiment"))
		default:
			c.Error(err)
			c.JSON(http.StatusInternalServerError, api.Error("could not create experiment"))
		}
		return
	}

	// If the experiment is marked as ready, create the run for the experiment.
	// NOTE: there is a potential race condition here if the experiment is created and
	// then modified again before the run is created. The Flask run method checks for
	// this and handles it by returning an error which is simply logged here.
	if experiment.Status == enum.ExperimentStatusReady {
		if err = s.flask.Run(ctx, experiment.ID); err != nil {
			// NOTE: if the experiment is ready but not runable, we do not return an
			// error since the experiment was created successfully, just not run. The
			// user will have to mark the experiment as a draft and re-run it again.
			log := logger.Tracing(c)
			log.ErrorAttrs(ctx, "could not run experiment after update", slog.Any("err", err))
		}
	}

	// Telemetry metric
	if telemetry.RunsCreatedCounter != nil {
		telemetry.RunsCreatedCounter.Add(ctx, 1, metric.WithAttributeSet(attribute.NewSet(
			telemetry.UserAttributes(c)...,
		)))
	}

	if htmx.IsHTMXRequest(c) {
		// Redirect user to the task detail page if the experiment status is draft.
		if experiment.Status == enum.ExperimentStatusDraft {
			htmx.Redirect(c, http.StatusSeeOther, "/tasks/"+taskID.String())
			return
		}
		// Redirect user to the experiment detail page if the experiment status is ready.
		htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.Slug)
		return
	}

	// Else, convert the experiment back to the API type
	if out, err = api.NewExperiment(experiment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not serialize experiment"))
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) RetrieveExperiment(c *gin.Context) {
	var (
		hep *HTTPError
		out *api.Experiment
	)
	ctx, _, spanEnd := newSpan(c, "api.retrieveExperiment")
	defer func() {
		var e error
		if hep != nil && hep.err != nil {
			e = hep.err
		}
		spanEnd("retrieved experiment", e)
	}()

	out, hep = s.retrieveExperiment(ctx, c)
	if hep != nil {
		if hep.err != nil {
			c.Error(hep.err)
		}
		c.JSON(hep.code, hep.reply)
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) EditExperiment(c *gin.Context) {
	var (
		hep *HTTPError
		out *api.Experiment
	)
	ctx, _, spanEnd := newSpan(c, "api.editExperiment")
	defer func() {
		var e error
		if hep != nil && hep.err != nil {
			e = hep.err
		}
		spanEnd("loaded experiment for edit", e)
	}()

	out, hep = s.retrieveExperiment(ctx, c)
	if hep != nil {
		if hep.err != nil {
			c.Error(hep.err)
		}
		c.JSON(hep.code, hep.reply)
		return
	}

	data := scene.New(c).WithAPIData(out)

	// Get the agent created date to display in the experiment form.
	if session := scene.GetSession(c); session != nil && session.AgentID != nil {
		if agent, err := s.store.RetrieveAgent(ctx, *session.AgentID); err == nil {
			data["AgentCreated"] = agent.Created
		}
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/experiments/partials/draft.html",
		HTMLData: data,
	})
}

func (s *Server) retrieveExperiment(ctx context.Context, c *gin.Context) (out *api.Experiment, _ *HTTPError) {
	var (
		err        error
		id         ulid.ULID
		experiment *models.Experiment
	)

	// Parse the ID from the URL
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		return nil, &HTTPError{
			code:  http.StatusNotFound,
			reply: api.Error("experiment not found"),
		}
	}
	trace.SpanFromContext(ctx).SetAttributes(teltrace.UlidAttrs("experiment.id", id)...)

	modal := c.Query("modal")

	// Fetch the experiment from the store
	if experiment, err = s.store.RetrieveExperiment(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, &HTTPError{
				code:  http.StatusNotFound,
				reply: api.Error("experiment not found"),
			}
		}

		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not retrieve experiment"),
		}
	}

	// Handle modal requests as early as possible
	if modal != "" && modal == "delete" {
		s.DeleteModalView(c, "experiment", experiment.Name, "/v1/experiments/"+id.String())
		return nil, nil
	}

	// Convert the experiment to the API type
	if out, err = api.NewExperiment(experiment); err != nil {
		return nil, &HTTPError{
			err:   err,
			code:  http.StatusInternalServerError,
			reply: api.Error("could not retrieve experiment"),
		}
	}

	return out, nil
}

// Returns the task's metric scores for all of the experiment's generations as
// JSON to be used with charts on the experiment detail page.
func (s *Server) ExperimentScores(c *gin.Context) {
	var (
		err          error
		experimentID ulid.ULID
		tx           txn.Txn
		experiment   *models.Experiment
		generations  *models.GenerationPage
		metrics      *models.MetricPage
		out          *api.ExperimentScores
	)
	ctx, span, spanEnd := newSpan(c, "api.experimentScores")
	defer func() { spanEnd("retrieved experiment scores", err) }()

	// Parse the experiment ID from the URL
	if experimentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("experiment.id", experimentID)...)

	// Start a readonly transaction
	//
	// TODO: replace these transaction calls with a single SQL JOIN between the
	// experiment, metrics, and generations tables to get scores with type names
	if tx, err = s.store.Begin(ctx, store.ReadOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not begin transaction"))
		return
	}
	defer tx.Rollback()

	// Fetch the experiment from the store (to get the TaskID)
	if experiment, err = tx.RetrieveExperiment(experimentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get experiment"))
		return
	}

	// Fetch experiment generations from the store (to get the scores)
	if generations, err = tx.ListGenerations(experiment.ID, &models.ULIDCursor{}); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list model results"))
		return
	}

	// Fetch the task metrics from the store (to get the metric type names)
	if metrics, err = tx.ListMetrics(experiment.TaskID, &models.ULIDCursor{}); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list task metrics"))
		return
	}

	// Commit the transaction
	tx.Commit()

	// Gather each metric's scores (by type name) for all generations
	out = &api.ExperimentScores{Scores: make(map[string][]float64, len(metrics.Metrics))}
	for _, metric := range metrics.Metrics {
		// Grab the name and initialize this metric's slice for scores
		name := metric.Type.String()
		out.Scores[name] = make([]float64, 0, len(generations.Generations))

		// Gather each generation's score for this metric, if available
		for _, generation := range generations.Generations {
			if score, ok := generation.Scores[metric.ID]; ok {
				out.Scores[name] = append(out.Scores[name], score)
			}
		}
	}

	// Offer JSON
	c.JSON(http.StatusOK, out)
}

func (s *Server) UpdateExperiment(c *gin.Context) {
	var (
		err        error
		tx         txn.Txn
		id         ulid.ULID
		in         *api.Experiment
		out        *api.Experiment
		experiment *models.Experiment
		createRun  bool
	)
	ctx, span, spanEnd := newSpan(c, "api.updateExperiment")
	defer func() { spanEnd("updated experiment", err) }()

	// Get the method from the request
	method := c.Request.Method

	// Parse the ID from the URL
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("experiment.id", id)...)

	// Bind the request body to the experiment model
	in = &api.Experiment{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse experiment data"))
		return
	}

	// Validate the input data
	if err = in.Validate(method); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Start a database transaction to begin the update operation
	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
		return
	}
	defer tx.Rollback()

	// Fetch the existing experiment from the store
	if experiment, err = tx.RetrieveExperiment(id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
		return
	}

	// Check if the state has changed to ready from a non-ready state, requiring an
	// experiment run to be created after the patch operation is complete.
	createRun = in.Status == enum.ExperimentStatusReady && experiment.Status != enum.ExperimentStatusReady

	// Either perform a full update of all model fields (PUT) or a partial update
	// of only the fields provided in the request (PATCH).
	// NOTE: Update will zero-out fields not provided in the request whereas Patch
	// ignores any zero-valued fields in the request.
	switch method {
	case http.MethodPut:
		err = in.Update(experiment)
	case http.MethodPatch:
		err = in.Patch(experiment)
	default:
		err = fmt.Errorf("unsupported method: %s", method)
	}

	if err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error("could not update experiment"))
		return
	}

	// Update the experiment in the store
	if err = tx.UpdateExperiment(experiment); err != nil {
		// NOTE: we should have already encountered the NotFound error above, so
		// ignoring it here because that would be an internal error.
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("could not update experiment, changes conflict with an existing experiment"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
		return
	}

	// Commit the patched record back to the database
	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
		return
	}

	// If experiment was changed to ready then create a run for it.
	// NOTE: this has to happen outside of the database transaction to avoid a write
	// deadlock on the database. There is a potential race condition here if the
	// experiment is created and then modified again before the run is created. The
	// Flask run method checks for this and handles it by returning an error which is
	// simply logged here.
	if createRun {
		if err = s.flask.Run(c.Request.Context(), experiment.ID); err != nil {
			// NOTE: if the experiment is ready but not runable, we do not return an
			// error since the experiment was updated successfully, just not run. The
			// user will have to mark the experiment as a draft and re-run it again.
			log := logger.Tracing(c)
			log.ErrorAttrs(c.Request.Context(), "could not run experiment after update", slog.Any("err", err))
		}
	}

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		if experiment.Status == enum.ExperimentStatusReady {
			htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+experiment.Slug)
			return
		} else {
			htmx.Redirect(c, http.StatusSeeOther, "/tasks/"+experiment.TaskID.String())
			return
		}
	}

	// Convert the experiment back to the API type
	if out, err = api.NewExperiment(experiment); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update experiment"))
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteExperiment(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteExperiment")
	defer func() { spanEnd("deleted experiment", err) }()

	// Parse the ID from the URL
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("experiment.id", id)...)

	if err = s.store.DeleteExperiment(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete experiment"))
		return
	}

	// Handle HTMX requests
	if htmx.TriggerDeleteEvent(c, htmx.HTMXExperiment) {
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// CloneExperiment creates a new experiment with the same configuration as the
// original experiment and then redirects to the edit page for the new experiment.
// The name of the new experiment is the original name with 6 random alpha
// characters appended to it and the status is set to "Draft".
func (s *Server) CloneExperiment(c *gin.Context) {
	var (
		err      error
		id       ulid.ULID
		tx       txn.Txn
		original *models.Experiment
		clone    *models.Experiment
		out      *api.Experiment
	)
	ctx, span, spanEnd := newSpan(c, "api.cloneExperiment")
	defer func() { spanEnd("cloned experiment", err) }()

	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("experiment.id", id)...)

	if tx, err = s.store.Begin(ctx, store.WriteOpts); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not begin transaction"))
		return
	}
	defer tx.Rollback()

	if original, err = tx.RetrieveExperiment(id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve experiment"))
		return
	}

	clone = &models.Experiment{
		Name:        original.Name + " - " + randstr.Alpha(6),
		Status:      enum.ExperimentStatusDraft,
		TaskID:      original.TaskID,
		LLMID:       original.LLMID,
		Prompts:     make(models.Prompts, len(original.Prompts)),
		ModelParams: make(models.ModelParameters, len(original.ModelParams)),
		TestCases:   original.TestCases,
	}

	copy(clone.Prompts, original.Prompts)
	maps.Copy(clone.ModelParams, original.ModelParams)

	if original.AvailableCapabilities != nil {
		clone.AvailableCapabilities = &models.ExperimentCapabilities{
			Integration: original.AvailableCapabilities.Integration,
			Tools:       append([]ulid.ULID(nil), original.AvailableCapabilities.Tools...),
			Resources:   append([]ulid.ULID(nil), original.AvailableCapabilities.Resources...),
			Prompts:     append([]ulid.ULID(nil), original.AvailableCapabilities.Prompts...),
		}
	}

	if err = tx.CreateExperiment(clone); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not clone experiment"))
		return
	}

	if err = tx.Commit(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not commit transaction"))
		return
	}

	if htmx.IsHTMXRequest(c) {
		htmx.Redirect(c, http.StatusSeeOther, "/experiments/"+clone.ID.String()+"/edit")
		return
	}

	if out, err = api.NewExperiment(clone); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not serialize experiment"))
		return
	}
	c.JSON(http.StatusCreated, out)
}
