// MetricType tests are intentionally hand-written (not metric_gen_test.go): go:generate uses
// -no-tests because sparse uint8 values, the computed block at offset 64, and terminator consts
// are incompatible with enumify's generated TestStringer (sorted Values index vs value-indexed String).
package enum

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/enumify"
)

func TestMetricType_enumifyHarness(t *testing.T) {
	suite := enumify.TestSuite[MetricType, [][]string]{
		Values: []MetricType{
			MetricTypeUnknown,
			MetricTypeBoolean,
			MetricTypeThreePointLikert,
			MetricTypeFivePointLikert,
			MetricTypeCategorical,
			MetricTypeNumeric,
			MetricTypeRanking,
			metricTypeUserTerminator,
			MetricTypeComputed,
			MetricTypeGradeLevel,
			MetricTypeReadingEase,
			MetricTypeWordTokenCount,
			MetricPromptResponseCoherence,
			metricTypeComputedTerminator,
		},
		Names:  metricTypeNames,
		ICase:  true,
		ISpace: true,
	}

	t.Run("Interface", suite.TestInterface)
	t.Run("Parse", suite.TestParse)
	t.Run("Database", suite.TestDatabase)
	t.Run("StringBounds", suite.TestStringBounds)
}

// Test that each MetricType value returns the correct string from the metricTypeNames table.
func TestMetricType_stringByValue(t *testing.T) {
	for _, v := range []MetricType{
		MetricTypeUnknown,
		MetricTypeBoolean,
		MetricTypeComputed,
		MetricTypeGradeLevel,
	} {
		require.Equal(t, metricTypeNames[0][uint8(v)], v.String(), "value %d", v)
	}
}

// Test that parsing the string "unknown" gives MetricTypeUnknown, not a value from a gap.
func TestMetricType_gapNotParsedAsSlug(t *testing.T) {
	got, err := ParseMetricType("unknown")
	require.NoError(t, err)
	require.Equal(t, MetricTypeUnknown, got)
}

// Test if IsComputed correctly identifies which metric types are computed.
func TestMetricType_IsComputed(t *testing.T) {
	require.False(t, MetricTypeBoolean.IsComputed())       // This is not computed
	require.True(t, MetricTypeComputed.IsComputed())       // This is computed
	require.True(t, MetricTypeWordTokenCount.IsComputed()) // This is also computed
	require.False(t, MetricType(7).IsComputed())           // This is outside both blocks
}

// Test that MetricType.Icon() returns expected icon keywords for certain metric types.
func TestMetricType_Icon(t *testing.T) {
	require.Contains(t, MetricTypeBoolean.Icon(), "lightbulb")   // User metric gets lightbulb
	require.Contains(t, MetricTypeComputed.Icon(), "calculator") // Computed metric gets calculator
}

func TestMetricType_FormatScore(t *testing.T) {
	t.Run("FormatScoreList", func(t *testing.T) {
		require.Equal(t, "Yes", MetricTypeBoolean.FormatScore(1))
		require.Equal(t, "No", MetricTypeBoolean.FormatScore(0))
		require.Equal(t, "Positive", MetricTypeThreePointLikert.FormatScore(1))
		require.Equal(t, "Very Negative", MetricTypeFivePointLikert.FormatScore(-2))
		require.Equal(t, "Very Positive", MetricTypeFivePointLikert.FormatScore(2))
		require.Equal(t, "72.50%", MetricTypeNumeric.FormatScore(0.725))
	})

	t.Run("FormatBooleanSummary", func(t *testing.T) {
		in := ScoreFormatInput{
			Total: 4,
			Counts: map[string]int64{
				"0": 1,
				"1": 3,
			},
		}
		require.Equal(t, "3/4 - Yes", MetricTypeBoolean.FormatScores(ScoreFormatSummary, in))
		require.Equal(t, "badge-subtle-success", MetricTypeBoolean.Badge(ScoreFormatSummary, in))

		in.Counts = map[string]int64{"0": 2, "1": 2}
		in.Total = 4
		// Tie prefers higher score (Yes).
		require.Equal(t, "2/4 - Yes", MetricTypeBoolean.FormatScores(ScoreFormatSummary, in))
		require.Equal(t, "badge-subtle-success", MetricTypeBoolean.Badge(ScoreFormatSummary, in))
	})

	t.Run("FormatThreePointLikertSummary", func(t *testing.T) {
		in := ScoreFormatInput{
			Counts: map[string]int64{"-1": 1, "0": 2, "1": 5},
		}
		require.Equal(t, "Positive", MetricTypeThreePointLikert.FormatScores(ScoreFormatSummary, in))
		require.Equal(t, "badge-subtle-success", MetricTypeThreePointLikert.Badge(ScoreFormatSummary, in))
	})

	t.Run("FormatFivePointLikertSummary", func(t *testing.T) {
		in := ScoreFormatInput{RawAverage: 1.3}
		require.Equal(t, "4.3 - Positive", MetricTypeFivePointLikert.FormatScores(ScoreFormatSummary, in))
		require.Equal(t, "badge-subtle-success", MetricTypeFivePointLikert.Badge(ScoreFormatSummary, in))

		in.RawAverage = -2.3
		require.Equal(t, "1.0 - Very Negative", MetricTypeFivePointLikert.FormatScores(ScoreFormatSummary, in))
		require.Equal(t, "badge-subtle-danger", MetricTypeFivePointLikert.Badge(ScoreFormatSummary, in))
	})

	t.Run("FormatNumericSummary", func(t *testing.T) {
		in := ScoreFormatInput{RawAverage: 0.825}
		require.Equal(t, "82.50%", MetricTypeNumeric.FormatScores(ScoreFormatSummary, in))
		require.Equal(t, "badge-subtle-success", MetricTypeNumeric.Badge(ScoreFormatSummary, in))
	})

	t.Run("NormalizeFivePointLikertDisplay", func(t *testing.T) {
		require.Equal(t, 1.0, normalizeFivePointLikertDisplay(-2))
		require.Equal(t, 3.0, normalizeFivePointLikertDisplay(0))
		require.Equal(t, 5.0, normalizeFivePointLikertDisplay(2))
	})
}
