package scoring

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScoring_FormatScores(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		require.Equal(t, "Yes", Boolean.FormatScores(FormatList, Input{Value: 1}))
		require.Equal(t, "No", Boolean.FormatScores(FormatList, Input{Value: 0}))
		require.Equal(t, "Positive", ThreePointLikert.FormatScores(FormatList, Input{Value: 1}))
		require.Equal(t, "Very Negative", FivePointLikert.FormatScores(FormatList, Input{Value: -2}))
		require.Equal(t, "Very Positive", FivePointLikert.FormatScores(FormatList, Input{Value: 2}))
		require.Equal(t, "72.50%", Numeric.FormatScores(FormatList, Input{Value: 0.725}))
		opts := []Option{{Label: "Red", Value: 1}, {Label: "Blue", Value: 2}}
		require.Equal(t, "Red", Categorical.FormatScores(FormatList, Input{Value: 1, Options: opts}))
		require.Equal(t, "Blue", Ranking.FormatScores(FormatList, Input{Value: 2, Options: opts}))
		require.Equal(t, "", Categorical.FormatScores(FormatList, Input{Value: 1}))
		require.Equal(t, "badge-subtle-secondary", Categorical.Badge(FormatList, Input{Value: 1, Options: opts}))
	})

	t.Run("BooleanSummary", func(t *testing.T) {
		in := Input{
			Total: 4,
			Counts: map[string]int64{
				"0": 1,
				"1": 3,
			},
		}
		require.Equal(t, "3/4 - Yes", Boolean.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-success", Boolean.Badge(FormatSummary, in))

		in.Counts = map[string]int64{"0": 2, "1": 2}
		in.Total = 4
		// Tie prefers higher score (Yes).
		require.Equal(t, "2/4 - Yes", Boolean.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-success", Boolean.Badge(FormatSummary, in))

		in.Counts = map[string]int64{"0": 2, "1": 1}
		in.Total = 3
		require.Equal(t, "1/3 - Yes", Boolean.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-success", Boolean.Badge(FormatSummary, in))
	})

	t.Run("ThreePointLikertSummary", func(t *testing.T) {
		in := Input{
			Counts: map[string]int64{"-1": 1, "0": 2, "1": 5},
		}
		require.Equal(t, "2/2 - Positive", ThreePointLikert.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-success", ThreePointLikert.Badge(FormatSummary, in))
	})

	t.Run("FivePointLikertSummary", func(t *testing.T) {
		in := Input{RawAverage: 1.3}
		require.Equal(t, "3.3/4 - Positive", FivePointLikert.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-success", FivePointLikert.Badge(FormatSummary, in))

		in.RawAverage = -2.3
		require.Equal(t, "0.0/4 - Very Negative", FivePointLikert.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-danger", FivePointLikert.Badge(FormatSummary, in))
	})

	t.Run("NumericSummary", func(t *testing.T) {
		in := Input{RawAverage: 0.825}
		require.Equal(t, "82.50%", Numeric.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-success", Numeric.Badge(FormatSummary, in))
	})

	t.Run("CategoricalSummary", func(t *testing.T) {
		in := Input{
			Options: []Option{{Label: "Red", Value: 1}, {Label: "Blue", Value: 2}},
			Counts:  map[string]int64{"1": 1, "2": 3},
		}
		require.Equal(t, "Blue", Categorical.FormatScores(FormatSummary, in))
		require.Equal(t, "badge-subtle-secondary", Categorical.Badge(FormatSummary, in))
	})

	t.Run("NormalizeFivePointLikertDisplay", func(t *testing.T) {
		require.Equal(t, 0.0, normalizeFivePointLikertDisplay(-2))
		require.Equal(t, 2.0, normalizeFivePointLikertDisplay(0))
		require.Equal(t, 4.0, normalizeFivePointLikertDisplay(2))
	})
}
