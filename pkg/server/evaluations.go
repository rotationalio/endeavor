package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

const (
	evaluationsListTemplate    = "studio/evaluations/partials/list.html"
	evaluationsSummaryTemplate = "studio/evaluations/partials/summary.html"
	evaluationsCompareTemplate = "studio/evaluations/partials/compare.html"
)

// ListEvaluations is an HTMX endpoint designed to display evaluation feedback
// for each reviewer. The data will also include reviewer comments and metric details.
func (s *Server) ListEvaluations(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		in           *api.EvaluationListQuery
		out          *api.EvaluationList
		metrics      []*models.Metric
		generations  []*models.Generation
		metricScores map[ulid.ULID][]*models.Score
	)

	in = &api.EvaluationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse evaluation list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate evaluation list query")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		// Retrieve the experiment
		var experiment *models.Experiment
		if experiment, err = tx.RetrieveExperiment(in.ExperimentID); err != nil {
			return err
		}

		// Retrieve metrics for the experiment
		var metricCursor tidal.Cursor[*models.Metric]
		metricFilter := filter.New().Where("task_id", filter.Eq, experiment.TaskID).And("is_system", filter.Is, tidal.False)
		if metricCursor, err = tx.ListMetrics(metricFilter); err != nil {
			return err
		}
		defer metricCursor.CloseRows()

		if metrics, err = metricCursor.List(); err != nil {
			return err
		}

		// Retrieve generations for the experiment
		var generationCursor tidal.Cursor[*models.Generation]
		generationFilter := filter.New().Where("experiment_id", filter.Eq, experiment.ID)
		if generationCursor, err = tx.ListGenerations(generationFilter); err != nil {
			return err
		}
		defer generationCursor.CloseRows()

		if generations, err = generationCursor.List(); err != nil {
			return err
		}

		generationIDs := make(map[ulid.ULID]struct{}, len(generations))
		for _, generation := range generations {
			if generation == nil {
				continue
			}
			generationIDs[generation.ID] = struct{}{}
		}

		// Retrieve scores for each metric
		metricScores = make(map[ulid.ULID][]*models.Score)
		for _, metric := range metrics {
			var scores []*models.Score
			scoreFilter := filter.New().Where("metric_id", filter.Eq, metric.ID)
			if scores, err = tx.ListUserFeedback(scoreFilter); err != nil {
				return err
			}

			filtered := make([]*models.Score, 0, len(scores))
			for _, score := range scores {
				if score == nil || score.GenerationID.IsZero() {
					continue
				}
				if _, ok := generationIDs[score.GenerationID]; !ok {
					continue
				}
				filtered = append(filtered, score)
			}
			metricScores[metric.ID] = filtered
		}

		return nil
	}); err != nil {
		return s.ReplyStoreError(err, resource.Evaluation)
	}

	out = api.NewEvaluationList(metrics, generations, metricScores)
	c.HTML(http.StatusOK, evaluationsListTemplate, scene.New(c).WithAPIData(out))
	return nil
}

// ListEvaluationsSummary is an HTMX endpoint that proivdes a summary of feedback
// scores for all generations on an experiment.
func (s *Server) ListEvaluationsSummary(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err         error
		in          *api.EvaluationSummaryQuery
		out         *api.EvaluationSummary
		summary     *models.EvaluationSummary
		experiment  *models.Experiment
		experiments []*models.Experiment
	)

	in = &api.EvaluationSummaryQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse evaluation summary list query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate evaluation summary list query")
	}

	if summary, err = s.store.EvaluationSummary(ctx, in.ExperimentID); err != nil {
		return s.ReplyStoreError(err, resource.Evaluation)
	}

	if out, err = api.NewEvaluationSummary(summary); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not create evaluation summary list")
	}

	// Get the task ID by retrieving the experiment.
	if experiment, err = s.store.RetrieveExperiment(ctx, in.ExperimentID); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	// Get experiments associated with the task.
	if experiments, err = s.store.ListExperiments(ctx, filter.New().Where("task_id", filter.Eq, experiment.TaskID)); err != nil {
		return s.ReplyStoreError(err, resource.Experiment)
	}

	// Set the can compare flag if there is more than 1 experiment associated with the task.
	out.CanCompare = len(experiments) > 1

	c.HTML(http.StatusOK, evaluationsSummaryTemplate, scene.New(c).WithAPIData(out))
	return nil
}

// CompareEvaluations is an HTMX endpoint that returns a comparison of feedback for two
// experiments in the UI.
func (s *Server) CompareEvaluations(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err               error
		in                *api.EvaluationCompareQuery
		out               *api.EvaluationComparison
		experiment        *models.Experiment
		comparedTo        *models.Experiment
		experimentSummary *models.EvaluationSummary
		comparedToSummary *models.EvaluationSummary
		experiments       []*models.Experiment
		experimentList    *api.ExperimentList
	)

	in = &api.EvaluationCompareQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse evaluation compare query")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate evaluation compare query")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		if experiment, err = tx.RetrieveExperiment(in.ExperimentID); err != nil {
			return err
		}

		experimentFilter := filter.New().Where("task_id", filter.Eq, experiment.TaskID)
		var cursor tidal.Cursor[*models.Experiment]
		if cursor, err = tx.ListExperiments(experimentFilter); err != nil {
			return err
		}
		defer cursor.CloseRows()

		if experiments, err = cursor.List(); err != nil {
			return err
		}

		if in.CompareExperimentID.IsZero() {
			for _, exp := range experiments {
				if exp != nil && !exp.ID.Equals(in.ExperimentID) {
					in.CompareExperimentID = exp.ID
					break
				}
			}
		}

		if in.CompareExperimentID.IsZero() {
			return api.Error(http.StatusPreconditionFailed, err, "no other experiments to compare to")
		}

		// Retrieve the experiment to compare
		if comparedTo, err = tx.RetrieveExperiment(in.CompareExperimentID); err != nil {
			return err
		}

		if !experiment.TaskID.Equals(comparedTo.TaskID) {
			return api.Error(http.StatusUnprocessableEntity, err, "experiments must belong to the same task")
		}

		// Retrieve the experiment summaries
		if experimentSummary, err = tx.EvaluationSummary(in.ExperimentID); err != nil {
			return err
		}

		if comparedToSummary, err = tx.EvaluationSummary(in.CompareExperimentID); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return s.ReplyHTTPError(err, resource.Evaluation)
	}

	experimentList = api.NewExperimentList(experiments, nil)
	if out, err = api.NewEvaluationComparison(experiment.TaskID, api.NewExperiment(experiment), api.NewExperiment(comparedTo), experimentList.Experiments, experimentSummary, comparedToSummary); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not create evaluation comparison")
	}

	c.HTML(http.StatusOK, evaluationsCompareTemplate, scene.New(c).WithAPIData(out))
	return nil
}
