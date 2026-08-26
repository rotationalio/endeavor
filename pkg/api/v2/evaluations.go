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
	Value    *float64  `json:"value,omitempty"`
}

type EvaluationSummary struct {
	HasFeedback bool                `json:"has_feedback"`
	Metrics     []*Metric           `json:"metrics"`
	Generations []*GenerationScores `json:"generations,omitempty"`
}

type GenerationScores struct {
	Generation *Generation      `json:"generation"`
	Scores     []*MetricSummary `json:"scores"`
}

type MetricSummary struct {
	MetricID ulid.ULID `json:"metric_id"`
	Score    string    `json:"score,omitempty"`
	Badge    string    `json:"badge,omitempty"`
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

func NewEvaluationList(metrics []*models.Metric, metricScores map[ulid.ULID][]*models.Score) (out *EvaluationList) {
	out = &EvaluationList{}

	// Add metrics to the response
	out.Metrics = make([]*Metric, len(metrics))
	for i, metric := range metrics {
		out.Metrics[i] = NewMetric(metric)
	}

	// Group scores by generation
	generationScores := make(map[ulid.ULID][]*UserFeedback)
	for _, scores := range metricScores {
		for _, score := range scores {
			value := score.Score
			feedback := &UserFeedback{
				User: NewUser(score.Reviewer),
				Scores: []*MetricScore{
					{
						MetricID: score.MetricID,
						Value:    &value,
					},
				},
			}
			generationScores[score.GenerationID] = append(generationScores[score.GenerationID], feedback)
		}
	}

	// Add generation reviews to the response
	out.Generations = make([]*GenerationReviews, len(generationScores))
	for id, feedback := range generationScores {
		// TODO: Retrieve generation title.
		generation := &Generation{
			DTO: DTO{ID: id},
		}
		out.Generations = append(out.Generations, &GenerationReviews{
			Generation: generation,
			Feedback:   feedback,
		})
	}

	return out
}

type EvaluationSummaryQuery struct {
	ExperimentID ulid.ULID `json:"experiment_id" form:"experiment_id,parser=encoding.TextUnmarshaler"`
}

func (q *EvaluationSummaryQuery) Validate() (err error) {
	if q.ExperimentID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("experiment_id"))
	}

	return err
}

func NewEvaluationSummary(summary *models.EvaluationSummary) (out *EvaluationSummary, err error) {
	out = &EvaluationSummary{}

	// Create lookup map for generations
	generations := make(map[ulid.ULID]*Generation)
	for _, generation := range summary.Generations {
		generations[generation.ID] = NewGeneration(generation)
	}

	// Add the metric summaries to the response
	out.Metrics = make([]*Metric, 0, len(summary.Metrics))
	out.Generations = make([]*GenerationScores, 0, len(generations))
	for _, metric := range summary.Metrics {
		out.Metrics = append(out.Metrics, NewMetric(metric))
		summaries := make([]*MetricSummary, 0, len(summary.MetricScores[metric.ID]))
		for _, scores := range summary.MetricScores[metric.ID] {
			summaries = append(summaries, NewMetricSummary(scores, metric))
			out.Generations = append(out.Generations, &GenerationScores{
				Generation: generations[scores.GenerationID],
				Scores:     summaries,
			})
		}
	}
	out.HasFeedback = len(out.Generations) > 0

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
	}
}

type EvaluationCompareQuery struct {
	ExperimentID        ulid.ULID `json:"experiment_id" form:"experiment_id,parser=encoding.TextUnmarshaler"`
	CompareExperimentID ulid.ULID `json:"compare_experiment_id" form:"compare_experiment_id,parser=encoding.TextUnmarshaler"`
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
	Metric     *Metric        `json:"metric"`
	Experiment *MetricSummary `json:"experiment"`
	ComparedTo *MetricSummary `json:"compared_to"`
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
			comparison.Metrics = append(comparison.Metrics, &EvaluationMetricComparison{
				Metric:     metric,
				Experiment: experimentScores[key],
				ComparedTo: comparedScores[key],
			})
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
