package api

import (
	"math"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// GenerationFeedback is the v2 payload for generation-scoped feedback.
// Scores is keyed by metric ID and contains normalized numeric values.
type GenerationFeedback struct {
	GenerationID ulid.ULID                  `json:"generation_id,omitempty"`
	Scores       map[string]*ScoreValidator `json:"scores"`
}

// ScoreValidator is a numeric score supplied for a human feedback metric.
type ScoreValidator float64

// Validate checks a score against the supplied metric definition.
func (s ScoreValidator) Validate(metric *models.Metric) error {
	value := float64(s)
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errors.ValidationError(nil, errors.IncorrectField("scores", "contains a non-finite score"))
	}

	if metric == nil {
		return errors.ValidationError(nil, errors.IncorrectField("scores", "metric has an unknown scoring method"))
	}

	switch metric.Scoring {
	case scoring.Boolean, scoring.ThreePointLikert, scoring.FivePointLikert, scoring.Categorical, scoring.Ranking:
		for _, option := range metric.Options {
			if value == option.Value {
				return nil
			}
		}
		if len(metric.Options) == 0 {
			switch metric.Scoring {
			case scoring.Boolean:
				if value == 0 || value == 1 {
					return nil
				}
			case scoring.ThreePointLikert:
				if value >= -1 && value <= 1 && value == math.Trunc(value) {
					return nil
				}
			case scoring.FivePointLikert:
				if value >= -2 && value <= 2 && value == math.Trunc(value) {
					return nil
				}
			}
		}
		return errors.ValidationError(nil, errors.IncorrectField("scores", "value is not valid for metric scoring"))
	case scoring.Numeric:
		if metric.MinScore != 0 && value < metric.MinScore {
			return errors.ValidationError(nil, errors.IncorrectField("scores", "value is below the metric minimum"))
		}
		if metric.MaxScore != 0 && value > metric.MaxScore {
			return errors.ValidationError(nil, errors.IncorrectField("scores", "value is above the metric maximum"))
		}
		if metric.Step > 0 {
			origin := metric.MinScore
			if math.Abs((value-origin)/metric.Step-math.Round((value-origin)/metric.Step)) > 1e-9 {
				return errors.ValidationError(nil, errors.IncorrectField("scores", "value does not match the metric step"))
			}
		}
		return nil
	default:
		return errors.ValidationError(nil, errors.IncorrectField("scores", "metric has an unknown scoring method"))
	}
}

// Validate checks the request shape. Metric ownership and scoring rules are
// validated by ScoreValidator after loading the task metrics.
func (in *GenerationFeedback) Validate() (err error) {
	if in == nil || len(in.Scores) == 0 {
		return errors.ValidationError(nil, errors.MissingField("scores"))
	}

	hasValue := false
	for metricID, value := range in.Scores {
		if _, parseErr := ulid.Parse(metricID); parseErr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("scores", "contains an invalid metric ID"))
			continue
		}
		if value == nil {
			continue
		}
		hasValue = true
	}
	if !hasValue {
		err = errors.ValidationError(err, errors.MissingField("scores"))
	}
	return err
}

// ModelScores parses the metric IDs and returns the normalized score map.
func (in *GenerationFeedback) ModelScores() (map[ulid.ULID]float64, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}

	out := make(map[ulid.ULID]float64, len(in.Scores))
	for metricID, value := range in.Scores {
		if value == nil {
			continue
		}
		id, err := ulid.Parse(metricID)
		if err != nil {
			return nil, errors.ValidationError(nil, errors.IncorrectField("scores", "contains an invalid metric ID"))
		}
		out[id] = float64(*value)
	}
	if len(out) == 0 {
		return nil, errors.ValidationError(nil, errors.MissingField("scores"))
	}
	return out, nil
}

// GenerationFeedbackResponse describes the saved scores and reviewer progress.
type GenerationFeedbackResponse struct {
	Success      bool               `json:"success"`
	GenerationID ulid.ULID          `json:"generation_id"`
	ReviewID     ulid.ULID          `json:"review_id"`
	Status       string             `json:"status"`
	Completed    int64              `json:"completed"`
	Total        int64              `json:"total"`
	Scores       map[string]float64 `json:"scores"`
}
