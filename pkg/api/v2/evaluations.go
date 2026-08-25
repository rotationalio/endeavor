package api

import (
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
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
