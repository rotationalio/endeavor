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
