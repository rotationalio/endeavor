package api_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// TestGenerationFeedbackValidation verifies valid scores are accepted while
// empty and malformed metric maps are rejected.
func TestGenerationFeedbackValidation(t *testing.T) {
	metricID := ulid.Make()
	value := api.ScoreValidator(0.75)

	in := &api.GenerationFeedback{
		Scores: map[string]*api.ScoreValidator{
			metricID.String(): &value,
		},
	}
	require.NoError(t, in.Validate())

	empty := &api.GenerationFeedback{Scores: map[string]*api.ScoreValidator{metricID.String(): nil}}
	require.Error(t, empty.Validate())

	invalid := &api.GenerationFeedback{Scores: map[string]*api.ScoreValidator{"not-a-metric": (*api.ScoreValidator)(&value)}}
	require.Error(t, invalid.Validate())
}

// TestScoreValidatorValidation verifies score values obey metric rules.
func TestScoreValidatorValidation(t *testing.T) {
	metric := &models.Metric{Scoring: scoring.Numeric, MinScore: 0, MaxScore: 1, Step: 0.25}
	require.NoError(t, api.ScoreValidator(0.5).Validate(metric))
	require.Error(t, api.ScoreValidator(0.6).Validate(metric))
	require.Error(t, api.ScoreValidator(math.NaN()).Validate(metric))
	require.Error(t, api.ScoreValidator(math.Inf(1)).Validate(metric))
}
