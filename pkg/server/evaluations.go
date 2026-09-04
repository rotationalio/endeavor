package server

import (
	"context"
	"math"
	"net/http"
	"sort"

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
	evaluationsListTemplate            = "studio/evaluations/partials/list.html"
	evaluationsSummaryTemplate         = "studio/evaluations/partials/summary.html"
	evaluationsDropdownSummaryTemplate = "studio/evaluations/partials/dropdown_summary.html"
	evaluationsCompareTemplate         = "studio/evaluations/partials/compare.html"
	evaluationsLeaderboardTemplate     = "studio/evaluations/partials/leaderboard.html"
	bestEvaluationTemplate             = "studio/evaluations/partials/best_evaluation.html"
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
func (s *Server) ListEvaluationsSummary(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err         error
			in          *api.EvaluationLeaderboardQuery
			out         *api.EvaluationSummaryList
			taskID      ulid.ULID
			experiments []*models.Experiment
		)

		in = &api.EvaluationLeaderboardQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse evaluation ranking query")
		}
		if err = in.Validate(); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate evaluation ranking query")
		}

		if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
			if in.TaskID.IsZero() {
				experiment, err := tx.RetrieveExperiment(in.ExperimentID)
				if err != nil {
					return err
				}
				taskID = experiment.TaskID
			} else {
				if taskID, err = tx.TaskExists(in.TaskID); err != nil {
					return err
				}
			}

			var cursor tidal.Cursor[*models.Experiment]
			if cursor, err = tx.ListExperiments(filter.New().Where("task_id", filter.Eq, taskID)); err != nil {
				return err
			}
			defer cursor.CloseRows()

			if experiments, err = cursor.List(); err != nil {
				return err
			}
			return nil
		}); err != nil {
			return s.ReplyStoreError(err, resource.Evaluation)
		}

		out = &api.EvaluationSummaryList{
			TaskID:       taskID,
			ExperimentID: in.ExperimentID,
			Ranking:      make([]*api.EvaluationLeaderboardEntry, 0, len(experiments)),
		}

		if out.Ranking, err = s.rankEvaluations(ctx, experiments); err != nil {
			return s.ReplyStoreError(err, resource.Evaluation)
		}

		c.HTML(http.StatusOK, htmlName, scene.New(c).WithAPIData(out))
		return nil
	}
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

// baselineExperiment returns the oldest experiment for a task that has been evaluated.
func (s *Server) baselineExperiment(ctx context.Context, taskID ulid.ULID) (*models.Experiment, error) {
	var baseline *models.Experiment

	err := s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		cursor, err := tx.ListExperiments(filter.Where("task_id", filter.Eq, taskID))
		if err != nil {
			return err
		}
		defer cursor.CloseRows()

		experiments, err := cursor.List()
		if err != nil {
			return err
		}
		for _, experiment := range experiments {
			if experiment == nil {
				continue
			}
			if baseline == nil || experiment.Created.Compare(baseline.Created) < 0 {
				baseline = experiment
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if baseline == nil {
		return nil, errors.ErrNotFound
	}

	summary, err := s.store.EvaluationSummary(ctx, baseline.ID)
	if err != nil {
		return nil, err
	}
	for _, metricSummaries := range summary.MetricScores {
		for _, metricSummary := range metricSummaries {
			if metricSummary != nil && metricSummary.Total > 0 {
				return baseline, nil
			}
		}
	}

	// The oldest experiment exists but has not been evaluated yet.
	return nil, nil
}

// rankEvaluations ranks the experiments in the leaderboard by score.
func (s *Server) rankEvaluations(ctx context.Context, experiments []*models.Experiment) ([]*api.EvaluationLeaderboardEntry, error) {
	rankings := make([]*api.EvaluationLeaderboardEntry, 0, len(experiments))
	var numTestCases int64
	if len(experiments) > 0 {
		testCases, err := s.store.ListTaskTestCases(ctx, filter.Where("task_id", filter.Eq, experiments[0].TaskID))
		if err != nil {
			return nil, err
		}
		numTestCases = int64(len(testCases))
	}

	type evaluatedExperiment struct {
		experiment     *models.Experiment
		summary        *models.EvaluationSummary
		score          float64
		feedbackCount  int64
		metricAverages map[ulid.ULID]float64
	}

	evaluated := make([]evaluatedExperiment, 0, len(experiments))
	bestMetricScores := make(map[ulid.ULID]float64)
	for _, experiment := range experiments {
		summary, err := s.store.EvaluationSummary(ctx, experiment.ID)
		if err != nil {
			return nil, err
		}

		var feedbackCount int64
		for _, metricSummaries := range summary.MetricScores {
			for _, metricSummary := range metricSummaries {
				if metricSummary == nil || metricSummary.Total <= 0 {
					continue
				}
				feedbackCount += metricSummary.Total
			}
		}
		if feedbackCount == 0 {
			continue
		}

		metricAverages := make(map[ulid.ULID]float64)
		for _, metric := range summary.Metrics {
			if metric == nil {
				continue
			}
			var metricTotal float64
			var metricCount int64
			for _, metricSummary := range summary.MetricScores[metric.ID] {
				if metricSummary == nil || metricSummary.Total <= 0 {
					continue
				}
				metricTotal += metric.Scoring.Normalize(metricSummary.RawAverage) * float64(metricSummary.Total)
				metricCount += metricSummary.Total
			}
			if metricCount > 0 {
				metricAverage := metricTotal / float64(metricCount)
				metricAverages[metric.ID] = metricAverage
				if currentBest, ok := bestMetricScores[metric.ID]; !ok || metricAverage > currentBest {
					bestMetricScores[metric.ID] = metricAverage
				}
			}
		}
		if len(metricAverages) == 0 {
			continue
		}

		var score float64
		for _, metricAverage := range metricAverages {
			score += metricAverage
		}
		score /= float64(len(metricAverages))
		evaluated = append(evaluated, evaluatedExperiment{
			experiment:     experiment,
			summary:        summary,
			score:          score,
			feedbackCount:  feedbackCount,
			metricAverages: metricAverages,
		})
	}

	for _, evaluation := range evaluated {
		var metricWinsCount int64
		for metricID, metricAverage := range evaluation.metricAverages {
			if metricAverage == bestMetricScores[metricID] {
				metricWinsCount++
			}
		}
		summary, err := api.NewEvaluationSummary(evaluation.summary)
		if err != nil {
			return nil, err
		}
		for _, metricSummary := range summary.MetricSummaries {
			metricID := metricSummary.Metric.ID
			if metricAverage, ok := evaluation.metricAverages[metricID]; ok {
				if bestScore, ok := bestMetricScores[metricID]; ok && metricSummary.Score != "" {
					metricSummary.IsWin = math.Abs(metricAverage-bestScore) < 1e-9
				}
			}
		}
		experiment := api.NewExperiment(evaluation.experiment)
		if experiment.ModelName == "" && evaluation.experiment.ModelID.Valid {
			model, err := s.store.RetrieveModel(ctx, evaluation.experiment.ModelID.ULID)
			if err != nil {
				return nil, err
			}
			if model != nil {
				experiment.ModelName = model.Name
			}
		}
		if experiment.Usage == nil && evaluation.experiment.UsageID.Valid {
			usage, err := s.store.RetrieveUsage(ctx, evaluation.experiment.UsageID.ULID)
			if err != nil {
				return nil, err
			}
			experiment.Usage = api.NewUsage(usage)
		}
		rankings = append(rankings, &api.EvaluationLeaderboardEntry{
			Experiment:      experiment,
			Summary:         summary,
			Score:           evaluation.score,
			FeedbackCount:   evaluation.feedbackCount,
			MetricWinsCount: metricWinsCount,
			TotalMetrics:    int64(len(evaluation.summary.Metrics)),
			NumTestCases:    numTestCases,
		})
	}

	comparisonsCount := int64(len(rankings) - 1)
	for _, ranking := range rankings {
		ranking.ComparisonsCount = comparisonsCount
	}

	if len(rankings) > 0 {
		baseline, err := s.baselineExperiment(ctx, experiments[0].TaskID)
		if err != nil {
			return nil, err
		}
		if baseline != nil {
			var baselineScore *float64
			var baselineRanking *api.EvaluationLeaderboardEntry
			baselineMetricScores := make(map[ulid.ULID]float64)
			type generationUsage struct {
				latency    float64
				cost       float64
				hasLatency bool
				hasCost    bool
				scores     map[ulid.ULID]float64
			}
			baselineGenerationUsage := make(map[string]generationUsage)
			for _, ranking := range rankings {
				if ranking.Experiment.ID.Equals(baseline.ID) {
					ranking.IsBaseline = true
					baselineRanking = ranking
					score := ranking.Score
					baselineScore = &score
					for _, metricSummary := range ranking.Summary.MetricSummaries {
						if metricSummary != nil && metricSummary.Score != "" {
							baselineMetricScores[metricSummary.Metric.ID] = metricSummary.RawScore
						}
					}
					for _, generation := range ranking.Summary.Generations {
						if generation == nil || generation.Generation == nil {
							continue
						}
						usage := generationUsage{scores: make(map[ulid.ULID]float64)}
						if generation.Generation.Latency != nil {
							usage.latency = generation.Generation.LatencySeconds()
							usage.hasLatency = true
						}
						if generation.Generation.APICost != nil {
							usage.cost = *generation.Generation.APICost
							usage.hasCost = true
						}
						for _, score := range generation.Scores {
							if score != nil && score.Score != "" {
								usage.scores[score.MetricID] = score.RawScore
							}
						}
						baselineGenerationUsage[generation.Generation.Title] = usage
					}
					break
				}
			}
			if baselineScore != nil {
				for _, ranking := range rankings {
					comparisonScore := ranking.Score - *baselineScore
					ranking.BaselineComparisonScore = &comparisonScore
					if baselineRanking.Experiment.Usage != nil && ranking.Experiment.Usage != nil {
						latencyComparison := ranking.Experiment.Usage.AvgLatencySeconds() - baselineRanking.Experiment.Usage.AvgLatencySeconds()
						costComparison := ranking.Experiment.Usage.APICost.Total() - baselineRanking.Experiment.Usage.APICost.Total()
						ranking.BaselineComparisonLatency = &latencyComparison
						ranking.BaselineComparisonCost = &costComparison
					}
					for _, metricSummary := range ranking.Summary.MetricSummaries {
						if baselineMetricScore, ok := baselineMetricScores[metricSummary.Metric.ID]; ok && metricSummary.Score != "" {
							metricComparisonScore := metricSummary.RawScore - baselineMetricScore
							metricSummary.BaselineComparisonScore = &metricComparisonScore
						}
					}
					for _, generation := range ranking.Summary.Generations {
						if generation == nil || generation.Generation == nil {
							continue
						}
						baselineUsage, ok := baselineGenerationUsage[generation.Generation.Title]
						if !ok {
							continue
						}
						if baselineUsage.hasLatency && generation.Generation.Latency != nil {
							comparison := generation.Generation.LatencySeconds() - baselineUsage.latency
							generation.BaselineComparisonLatency = &comparison
						}
						if baselineUsage.hasCost && generation.Generation.APICost != nil {
							comparison := *generation.Generation.APICost - baselineUsage.cost
							generation.BaselineComparisonCost = &comparison
						}
						for _, score := range generation.Scores {
							if score == nil || score.Score == "" {
								continue
							}
							if baselineScore, ok := baselineUsage.scores[score.MetricID]; ok {
								comparison := score.RawScore - baselineScore
								score.BaselineComparisonScore = &comparison
							}
						}
					}
				}
			}
		}
	}

	// Sort rankings by score and name (in the case of a tie)
	sort.SliceStable(rankings, func(i, j int) bool {
		if rankings[i].Score == rankings[j].Score {
			return rankings[i].Experiment.Name < rankings[j].Experiment.Name
		}
		return rankings[i].Score > rankings[j].Score
	})
	if len(rankings) > 0 {
		rankings[0].IsTopResult = true
	}
	return rankings, nil
}
