package api

import (
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type EvaluationList struct {
	Page        *paging.Page         `json:"page"`
	Metrics     []*Metric            `json:"metrics"`
	Generations []*GenerationReviews `json:"generations,omitempty"`
}

type GenerationReviews struct {
	Generation *Generation     `json:"generation"`
	Feedback   []*UserFeedback `json:"feedback"`
}

type UserFeedback struct {
	User     *User          `json:"user"`
	Scores   []*MetricScore `json:"scores"`
	Comments []*Comment     `json:"comments,omitempty"`
}

type MetricScore struct {
	MetricID ulid.ULID `json:"metric_id"`
	Score    string    `json:"score,omitempty"`
	Badge    string    `json:"badge,omitempty"`
}

type EvaluationSummary struct {
	HasFeedback     bool                       `json:"has_feedback"`
	CanCompare      bool                       `json:"can_compare"`
	Metrics         []*Metric                  `json:"metrics"`
	MetricSummaries []*EvaluationMetricSummary `json:"metric_summaries,omitempty"`
	Generations     []*GenerationScores        `json:"generations,omitempty"`
}

type EvaluationMetricSummary struct {
	Metric                  *Metric  `json:"metric"`
	Score                   string   `json:"score,omitempty"`
	RawScore                float64  `json:"-"`
	IsWin                   bool     `json:"is_win"`
	BaselineComparisonScore *float64 `json:"baseline_comparison_score,omitempty"`
}

type GenerationScores struct {
	Generation                *Generation      `json:"generation"`
	Scores                    []*MetricSummary `json:"scores"`
	BaselineComparisonLatency *float64         `json:"baseline_comparison_latency,omitempty"`
	BaselineComparisonCost    *float64         `json:"baseline_comparison_cost,omitempty"`
}

type MetricSummary struct {
	MetricID                ulid.ULID `json:"metric_id"`
	Score                   string    `json:"score,omitempty"`
	Badge                   string    `json:"badge,omitempty"`
	RawScore                float64   `json:"-"`
	BaselineComparisonScore *float64  `json:"baseline_comparison_score,omitempty"`
}

type EvaluationListQuery struct {
	paging.PageQuery
	ExperimentID ulid.ULID `json:"experiment_id" form:"experiment_id,parser=encoding.TextUnmarshaler"`
	GenerationID ulid.ULID `json:"generation_id" form:"generation_id,parser=encoding.TextUnmarshaler"`
	ReviewerID   ulid.ULID `json:"reviewer_id" form:"reviewer_id,parser=encoding.TextUnmarshaler"`
}

func (q *EvaluationListQuery) Validate() (err error) {
	err = q.PageQuery.Validate()

	if q.ExperimentID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("experiment_id"))
	}

	return err
}

func NewEvaluationList(
	metrics []*models.Metric,
	generations []*models.Generation,
	metricScores map[ulid.ULID][]*models.Score,
) (out *EvaluationList) {
	out = &EvaluationList{}

	out.Metrics = make([]*Metric, len(metrics))
	for i, metric := range metrics {
		out.Metrics[i] = NewMetric(metric)
	}

	metricByID := make(map[ulid.ULID]*models.Metric, len(metrics))
	for _, metric := range metrics {
		if metric == nil {
			continue
		}
		metricByID[metric.ID] = metric
	}

	generationByID := make(map[ulid.ULID]*Generation, len(generations))
	for _, generation := range generations {
		if generation == nil {
			continue
		}
		generationByID[generation.ID] = NewGeneration(generation)
	}

	type reviewerKey struct {
		generationID ulid.ULID
		reviewerID   ulid.ULID
	}

	feedbackByKey := make(map[reviewerKey]*UserFeedback)
	for _, scores := range metricScores {
		for _, score := range scores {
			if score == nil {
				continue
			}

			key := reviewerKey{
				generationID: score.GenerationID,
				reviewerID:   score.ReviewerID,
			}

			feedback := feedbackByKey[key]
			if feedback == nil {
				feedback = &UserFeedback{
					User:     NewUser(score.Reviewer),
					Comments: make([]*Comment, 0, len(score.Comments)),
				}
				for _, comment := range score.Comments {
					if comment == nil {
						continue
					}
					feedback.Comments = append(feedback.Comments, NewComment(comment))
				}
				feedbackByKey[key] = feedback
			}

			metric := metricByID[score.MetricID]
			if metric == nil {
				continue
			}

			feedback.Scores = append(feedback.Scores, NewMetricScore(score, metric))
		}
	}

	feedbackByGeneration := make(map[ulid.ULID][]*UserFeedback)
	for key, feedback := range feedbackByKey {
		feedbackByGeneration[key.generationID] = append(
			feedbackByGeneration[key.generationID],
			feedback,
		)
	}

	out.Generations = make([]*GenerationReviews, 0, len(generations))
	for _, generation := range generations {
		if generation == nil {
			continue
		}

		gen := generationByID[generation.ID]
		if gen == nil {
			continue
		}

		reviewers := feedbackByGeneration[generation.ID]
		if len(reviewers) == 0 {
			continue
		}

		for _, feedback := range reviewers {
			scoreByMetric := make(map[ulid.ULID]*MetricScore, len(feedback.Scores))
			for _, metricScore := range feedback.Scores {
				if metricScore == nil {
					continue
				}
				scoreByMetric[metricScore.MetricID] = metricScore
			}

			orderedScores := make([]*MetricScore, 0, len(metrics))
			for _, metric := range metrics {
				if metric == nil {
					continue
				}
				if metricScore, ok := scoreByMetric[metric.ID]; ok {
					orderedScores = append(orderedScores, metricScore)
				} else {
					orderedScores = append(orderedScores, &MetricScore{MetricID: metric.ID})
				}
			}
			feedback.Scores = orderedScores
		}

		out.Generations = append(out.Generations, &GenerationReviews{
			Generation: gen,
			Feedback:   reviewers,
		})
	}

	return out
}

func NewEvaluationSummary(summary *models.EvaluationSummary) (out *EvaluationSummary, err error) {
	out = &EvaluationSummary{}

	generations := make(map[ulid.ULID]*Generation)
	for _, generation := range summary.Generations {
		if generation == nil {
			continue
		}
		generations[generation.ID] = NewGeneration(generation)
	}

	// generation ID -> metric ID -> score summary
	scoresByGeneration := make(map[ulid.ULID]map[ulid.ULID]*models.ScoreSummary)
	for metricID, summaries := range summary.MetricScores {
		for _, scoreSummary := range summaries {
			if scoreSummary == nil {
				continue
			}
			if scoresByGeneration[scoreSummary.GenerationID] == nil {
				scoresByGeneration[scoreSummary.GenerationID] = make(map[ulid.ULID]*models.ScoreSummary)
			}
			scoresByGeneration[scoreSummary.GenerationID][metricID] = scoreSummary
		}
	}

	out.Metrics = make([]*Metric, 0, len(summary.Metrics))
	out.MetricSummaries = make([]*EvaluationMetricSummary, 0, len(summary.Metrics))
	for _, metric := range summary.Metrics {
		if metric == nil {
			continue
		}
		apiMetric := NewMetric(metric)
		out.Metrics = append(out.Metrics, apiMetric)
		var total float64
		var count int64
		counts := make(map[string]int64)
		for _, scoreSummary := range summary.MetricScores[metric.ID] {
			if scoreSummary == nil || scoreSummary.Total <= 0 {
				continue
			}
			total += scoreSummary.RawAverage * float64(scoreSummary.Total)
			count += scoreSummary.Total
			for value, occurrences := range scoreSummary.Counts {
				counts[value] += occurrences
			}
		}
		metricSummary := &EvaluationMetricSummary{Metric: apiMetric}
		if count > 0 {
			metricSummary.RawScore = metric.Scoring.Normalize(total / float64(count))
			metricSummary.Score = metric.Scoring.FormatScores(scoring.FormatSummary, scoring.Input{
				Total:      count,
				RawAverage: total / float64(count),
				Counts:     counts,
			})
		}
		out.MetricSummaries = append(out.MetricSummaries, metricSummary)
	}

	out.Generations = make([]*GenerationScores, 0, len(summary.Generations))
	for _, generation := range summary.Generations {
		if generation == nil {
			continue
		}

		gen := generations[generation.ID]
		if gen == nil {
			continue
		}

		genScores, ok := scoresByGeneration[generation.ID]
		if !ok {
			continue
		}

		rowScores := make([]*MetricSummary, 0, len(summary.Metrics))
		for _, metric := range summary.Metrics {
			if metric == nil {
				continue
			}
			if scoreSummary, ok := genScores[metric.ID]; ok {
				rowScores = append(rowScores, NewMetricSummary(scoreSummary, metric))
			} else {
				rowScores = append(rowScores, &MetricSummary{MetricID: metric.ID})
			}
		}

		out.Generations = append(out.Generations, &GenerationScores{
			Generation: gen,
			Scores:     rowScores,
		})
	}

	out.HasFeedback = len(out.Generations) > 0
	out.CanCompare = len(out.Generations) > 1

	return out, nil
}

func NewMetricSummary(summary *models.ScoreSummary, metric *models.Metric) (out *MetricSummary) {
	scores := scoring.Input{
		Total:      summary.Total,
		RawAverage: summary.RawAverage,
		Counts:     summary.Counts,
	}
	return &MetricSummary{
		MetricID: metric.ID,
		Score:    metric.Scoring.FormatScores(scoring.FormatSummary, scores),
		Badge:    metric.Scoring.Badge(scoring.FormatSummary, scores),
		RawScore: metric.Scoring.Normalize(summary.RawAverage),
	}
}

func NewMetricScore(score *models.Score, metric *models.Metric) *MetricScore {
	if score == nil || metric == nil {
		return &MetricScore{}
	}

	value := score.Score
	input := scoring.Input{Value: value}
	if len(metric.Options) > 0 {
		input.Options = make([]scoring.Option, 0, len(metric.Options))
		for _, option := range metric.Options {
			input.Options = append(input.Options, scoring.Option{
				Label: option.Label,
				Value: option.Value,
			})
		}
	}

	return &MetricScore{
		MetricID: metric.ID,
		Score:    metric.Scoring.FormatScores(scoring.FormatList, input),
		Badge:    metric.Scoring.Badge(scoring.FormatList, input),
	}
}

type EvaluationCompareQuery struct {
	ExperimentID        ulid.ULID `json:"experiment_id" form:"experiment_id,parser=encoding.TextUnmarshaler"`
	CompareExperimentID ulid.ULID `json:"compare_experiment_id" form:"compare_experiment_id,parser=encoding.TextUnmarshaler"`
}

type EvaluationLeaderboardQuery struct {
	TaskID       ulid.ULID `json:"task_id" form:"task_id,parser=encoding.TextUnmarshaler"`
	ExperimentID ulid.ULID `json:"experiment_id" form:"experiment_id,parser=encoding.TextUnmarshaler"`
}

func (q *EvaluationLeaderboardQuery) Validate() (err error) {
	if q.TaskID.IsZero() && q.ExperimentID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("task_id"))
	}
	return err
}

type EvaluationSummaryList struct {
	TaskID       ulid.ULID                     `json:"task_id"`
	ExperimentID ulid.ULID                     `json:"-"`
	Ranking      []*EvaluationLeaderboardEntry `json:"ranking"`
}

type EvaluationLeaderboardEntry struct {
	Experiment                *Experiment        `json:"experiment"`
	Summary                   *EvaluationSummary `json:"-"`
	Score                     float64            `json:"score"`
	BaselineComparisonScore   *float64           `json:"baseline_comparison_score,omitempty"`
	BaselineComparisonLatency *float64           `json:"baseline_comparison_latency,omitempty"`
	BaselineComparisonCost    *float64           `json:"baseline_comparison_cost,omitempty"`
	IsBaseline                bool               `json:"is_baseline"`
	IsTopResult               bool               `json:"is_top_result"`
	FeedbackCount             int64              `json:"feedback_count"`
	MetricWinsCount           int64              `json:"metric_wins_count"`
	TotalMetrics              int64              `json:"total_metrics"`
	NumTestCases              int64              `json:"num_test_cases"`
	ComparisonsCount          int64              `json:"comparisons_count"`
}

func (q *EvaluationCompareQuery) Validate() (err error) {
	if q.ExperimentID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("experiment_id"))
	}

	if q.ExperimentID.Equals(q.CompareExperimentID) {
		err = errors.ValidationError(err, errors.IncorrectField("compare_experiment_id", "cannot compare to the same experiment"))
	}

	return err
}

type EvaluationComparison struct {
	TaskID          ulid.ULID                         `json:"task_id"`
	Experiment      *Experiment                       `json:"experiment"`
	ComparedTo      *Experiment                       `json:"compared_to"`
	TaskExperiments []*Experiment                     `json:"task_experiments"`
	HasFeedback     bool                              `json:"has_feedback"`
	Metrics         []*Metric                         `json:"metrics"`
	Generations     []*EvaluationGenerationComparison `json:"generations"`
}

type EvaluationGenerationComparison struct {
	Generation *Generation                   `json:"generation"`
	Metrics    []*EvaluationMetricComparison `json:"metrics"`
}

type EvaluationMetricComparison struct {
	Metric               *Metric        `json:"metric"`
	Experiment           *MetricSummary `json:"experiment"`
	ComparedTo           *MetricSummary `json:"compared_to"`
	NormalizedDifference *float64       `json:"normalized_difference,omitempty"`
}

func NewEvaluationComparison(taskID ulid.ULID, experiment, comparedTo *Experiment, experiments []*Experiment, summaryModel, comparedSummaryModel *models.EvaluationSummary) (out *EvaluationComparison, err error) {
	var summary, comparedSummary *EvaluationSummary

	if summary, err = NewEvaluationSummary(summaryModel); err != nil {
		return nil, err
	}

	if comparedSummary, err = NewEvaluationSummary(comparedSummaryModel); err != nil {
		return nil, err
	}

	out = &EvaluationComparison{
		TaskID:          taskID,
		Experiment:      experiment,
		ComparedTo:      comparedTo,
		TaskExperiments: experiments,
	}

	if summary == nil {
		return out, nil
	}

	out.HasFeedback = summary.HasFeedback || (comparedSummary != nil && comparedSummary.HasFeedback)
	out.Metrics = summary.Metrics

	type scoreKey struct {
		generationName string
		metricID       ulid.ULID
	}

	scores := func(list *EvaluationSummary) map[scoreKey]*MetricSummary {
		out := make(map[scoreKey]*MetricSummary)
		if list == nil || !list.HasFeedback {
			return out
		}

		for _, generation := range list.Generations {
			if generation == nil || generation.Generation == nil {
				continue
			}

			for _, score := range generation.Scores {
				if score == nil {
					continue
				}
				out[scoreKey{generationName: generation.Generation.Title, metricID: score.MetricID}] = score
			}
		}

		return out
	}

	experimentScores := scores(summary)
	comparedScores := scores(comparedSummary)
	seen := make(map[string]struct{})

	addGeneration := func(generation *GenerationScores) {
		if generation == nil || generation.Generation == nil {
			return
		}

		if _, ok := seen[generation.Generation.Title]; ok {
			return
		}

		seen[generation.Generation.Title] = struct{}{}

		comparison := &EvaluationGenerationComparison{
			Generation: generation.Generation,
			Metrics:    make([]*EvaluationMetricComparison, 0, len(out.Metrics)),
		}

		for _, metric := range out.Metrics {
			if metric == nil {
				continue
			}

			key := scoreKey{generationName: generation.Generation.Title, metricID: metric.ID}
			metricComparison := &EvaluationMetricComparison{
				Metric:     metric,
				Experiment: experimentScores[key],
				ComparedTo: comparedScores[key],
			}
			if metricComparison.Experiment != nil && metricComparison.ComparedTo != nil {
				difference := metricComparison.ComparedTo.RawScore - metricComparison.Experiment.RawScore
				metricComparison.NormalizedDifference = &difference
			}
			comparison.Metrics = append(comparison.Metrics, metricComparison)
		}

		out.Generations = append(out.Generations, comparison)
	}

	for _, generation := range summary.Generations {
		addGeneration(generation)
	}
	if comparedSummary != nil {
		for _, generation := range comparedSummary.Generations {
			addGeneration(generation)
		}
	}

	return out, nil
}
