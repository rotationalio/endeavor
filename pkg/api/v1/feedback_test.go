package api_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

func TestNewEvaluationSummaryList(t *testing.T) {
	metricID := ulid.Make()
	generationWithFeedback := &models.Generation{BaseModel: models.BaseModel{ID: ulid.Make()}, Name: "A"}
	generationWithoutFeedback := &models.Generation{BaseModel: models.BaseModel{ID: ulid.Make()}, Name: "B"}
	metrics := []*models.Metric{
		{
			BaseModel: models.BaseModel{ID: metricID},
			Criterion: models.Criterion{Name: "Quality", Type: enum.MetricTypeBoolean},
		},
	}
	generations := []*models.Generation{generationWithoutFeedback, generationWithFeedback}

	t.Run("NoFeedback", func(t *testing.T) {
		out, err := api.NewEvaluationSummaryList(nil, metrics, generations)
		require.NoError(t, err)
		require.False(t, out.HasFeedback)
		require.Empty(t, out.Generations)
		require.Len(t, out.Metrics, 1)
	})

	t.Run("SomeFeedbackShowsAllGenerations", func(t *testing.T) {
		summaries := []*models.EvaluationsSummary{
			{
				GenerationID: generationWithFeedback.ID,
				MetricID:     metricID,
				Total:        2,
				ScoreCounts:  models.ScoreCounts{"1": 2},
			},
		}

		out, err := api.NewEvaluationSummaryList(summaries, metrics, generations)
		require.NoError(t, err)
		require.True(t, out.HasFeedback)
		require.Len(t, out.Generations, 2)
		require.Equal(t, "A", out.Generations[0].Generation.Name)
		require.Equal(t, "2/2 - Yes", out.Generations[0].Scores[0].Score)
		require.Equal(t, "B", out.Generations[1].Generation.Name)
		require.Empty(t, out.Generations[1].Scores[0].Score)
	})

	t.Run("SortsGenerationsByCreatedThenName", func(t *testing.T) {
		older := &models.Generation{
			BaseModel: models.BaseModel{ID: ulid.Make(), Created: time.Now().Add(-time.Hour)},
			Name:      "Older",
		}
		newer := &models.Generation{
			BaseModel: models.BaseModel{ID: ulid.Make(), Created: time.Now()},
			Name:      "Newer",
		}
		summaries := []*models.EvaluationsSummary{
			{GenerationID: older.ID, MetricID: metricID, Total: 1, ScoreCounts: models.ScoreCounts{"1": 1}},
		}

		out, err := api.NewEvaluationSummaryList(summaries, metrics, []*models.Generation{newer, older})
		require.NoError(t, err)
		require.Equal(t, "Older", out.Generations[0].Generation.Name)
		require.Equal(t, "Newer", out.Generations[1].Generation.Name)
	})
}
