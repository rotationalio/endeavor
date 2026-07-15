//go:build legacy_v1

// FIXME: (v2-store) retained v1 evaluations handlers for future v2 parity.

package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

// ListEvaluations is an HTMX endpoint designed to display evaluation feedback
// for each reviewer. The data will also include reviewer comments and metric details.
func (s *Server) ListEvaluations(c *gin.Context) {
	var (
		err        error
		experiment *models.Experiment
		feedback   *models.FeedbackPage
		metrics    *models.MetricPage
		cursor     *models.ULIDCursor
		in         *api.FeedbackListQuery
		out        *api.EvaluationList
	)
	ctx, span, spanEnd := newSpan(c, "api.listEvaluations")
	defer func() { spanEnd("listed evaluations", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &api.FeedbackListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse feedback list query"))
		return
	}

	if in.ExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("experiment id is required"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Experiment, in.ExperimentID))

	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	if experiment, err = s.store.RetrieveExperiment(ctx, in.ExperimentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve experiment"))
		return
	}

	if metrics, err = s.store.ListMetrics(ctx, experiment.TaskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics"))
		return
	}

	if feedback, err = s.store.ListEvaluations(ctx, in.ExperimentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list evaluations"))
		return
	}

	if out, err = api.NewEvaluationList(feedback, metrics.Metrics); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process evaluations request"))
		return
	}

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "studio/feedback/partials/list.html", data)
}

// ListEvaluationsSummary is an HTMX endpoint designed to provide a summary
// of feedback scores for all generations on an experiment.
func (s *Server) ListEvaluationsSummary(c *gin.Context) {
	var (
		err error
		in  *api.EvaluationSummaryQuery
		out *api.EvaluationSummaryList
	)
	ctx, span, spanEnd := newSpan(c, "api.listEvaluationsSummary")
	defer func() { spanEnd("listed evaluations summary", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &api.EvaluationSummaryQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse evaluation summary query"))
		return
	}

	if in.ExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("experiment id is required"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Experiment, in.ExperimentID))

	// Set the experiment ID so that when a user selects an experiment
	// they will be able to navigate to the correct experiment pages.
	s.BindStudioSession(c, StudioViewExperiment(in.ExperimentID))

	var experiment *models.Experiment
	if experiment, out, _, err = s.evaluationSummaryForExperiment(ctx, in.ExperimentID, nil); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process evaluations summary request"))
		return
	}

	data := scene.New(c).WithAPIData(out)
	if page, listErr := s.store.ListExperiments(ctx, experiment.TaskID, nil); listErr == nil {
		data["CanCompare"] = len(page.Experiments) > 1
	}

	c.HTML(http.StatusOK, "studio/evaluations/partials/summary.html", data)
}

// CompareEvaluations is an HTMX endpoint designed to allow users to compared
// feedback for two experiments in the UI.
func (s *Server) CompareEvaluations(c *gin.Context) {
	var (
		err               error
		in                *api.EvaluationCompareQuery
		out               *api.EvaluationComparison
		experiment        *models.Experiment
		comparedTo        *models.Experiment
		experimentSummary *api.EvaluationSummaryList
		comparedSummary   *api.EvaluationSummaryList
		metrics           []*models.Metric
		page              *models.ExperimentPage
		list              *api.ExperimentList
	)
	ctx, span, spanEnd := newSpan(c, "api.compareEvaluations")
	defer func() { spanEnd("compared evaluations", err) }()

	if !htmx.IsHTMXRequest(c) {
		err = ErrHTMXOnly
		c.JSON(http.StatusNotAcceptable, api.Error(ErrHTMXOnly))
		return
	}

	in = &api.EvaluationCompareQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse evaluation compare query"))
		return
	}

	if in.ExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("experiment id is required"))
		return
	}

	experiment, experimentSummary, metrics, err = s.evaluationSummaryForExperiment(ctx, in.ExperimentID, nil)
	if err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not compare evaluations"))
		return
	}

	if page, err = s.store.ListExperiments(ctx, experiment.TaskID, nil); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list experiments"))
		return
	}

	if list, err = api.NewExperimentList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiment list"))
		return
	}

	// If no compare experiment ID is provided, set it to the first experiment in the list while
	// ensuring that it is not the same as the experiment ID that appears in the Experiment A select.
	if in.CompareExperimentID.IsZero() || in.CompareExperimentID == in.ExperimentID {
		for _, taskExperiment := range page.Experiments {
			if taskExperiment != nil && taskExperiment.ID != in.ExperimentID {
				in.CompareExperimentID = taskExperiment.ID
				break
			}
		}
	}

	if in.CompareExperimentID.IsZero() {
		c.JSON(http.StatusBadRequest, api.Error("a second experiment is required to compare"))
		return
	}

	if comparedTo, err = s.store.RetrieveExperiment(ctx, in.CompareExperimentID); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve experiment"))
		return
	}

	if experiment.TaskID != comparedTo.TaskID {
		c.JSON(http.StatusBadRequest, api.Error("experiments must belong to the same task"))
		return
	}

	if _, comparedSummary, _, err = s.evaluationSummaryForExperiment(ctx, in.CompareExperimentID, metrics); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("experiment not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not compare evaluations"))
		return
	}

	experimentOut, err := api.NewExperiment(experiment)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiment"))
		return
	}

	comparedToOut, err := api.NewExperiment(comparedTo)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process experiment"))
		return
	}

	out = api.NewEvaluationComparison(experiment.TaskID, experimentOut, comparedToOut, list.Experiments, experimentSummary, comparedSummary)

	span.SetAttributes(attrs.ULID(resource.Experiment, experiment.ID))
	span.SetAttributes(attrs.String("compare_experiment", comparedTo.ID.String()))

	data := scene.New(c).WithAPIData(out)

	c.HTML(http.StatusOK, "studio/evaluations/partials/compare.html", data)
}

// evaluationSummaryForExperiment loads summary table data for one experiment.
// taskMetrics may be nil; metrics are loaded from the experiment's task when nil.
func (s *Server) evaluationSummaryForExperiment(ctx context.Context, experimentID ulid.ULID, taskMetrics []*models.Metric) (experiment *models.Experiment, out *api.EvaluationSummaryList, metrics []*models.Metric, err error) {
	var (
		generations *models.GenerationPage
		summaries   []*models.EvaluationsSummary
	)

	if experiment, err = s.store.RetrieveExperiment(ctx, experimentID); err != nil {
		return nil, nil, nil, err
	}

	metrics = taskMetrics
	if metrics == nil {
		var page *models.MetricPage
		if page, err = s.store.ListMetrics(ctx, experiment.TaskID, nil); err != nil {
			return nil, nil, nil, err
		}
		metrics = page.Metrics
	}

	if generations, err = s.store.ListGenerations(ctx, experimentID, nil); err != nil {
		return nil, nil, nil, err
	}

	if summaries, err = s.store.ListEvaluationsSummary(ctx, experimentID); err != nil {
		return nil, nil, nil, err
	}

	out, err = api.NewEvaluationSummaryList(summaries, metrics, generations.Generations)
	if err != nil {
		return nil, nil, nil, err
	}

	return experiment, out, metrics, nil
}
