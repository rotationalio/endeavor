package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestMetricType(t *testing.T) {
	testCase := &TestCase{
		Name: "MetricType",
		Values: []TestEnum{
			// User metrics
			enum.MetricTypeUnknown,
			enum.MetricTypeBoolean,
			enum.MetricTypeThreePointLikert,
			enum.MetricTypeFivePointLikert,
			enum.MetricTypeCategorical,
			enum.MetricTypeNumeric,
			enum.MetricTypeRanking,
			// Computed metrics
			enum.MetricTypeGradeLevel,
			enum.MetricTypeReadingEase,
			enum.MetricTypeWordTokenCount,
			enum.MetricPromptResponseCoherence,
		},
		Strings: []string{
			"unknown", "boolean", "3-point-likert", "5-point-likert",
			"categorical", "numeric", "ranking", "grade-level", "reading-ease",
			"token-count", "pr-coherence",
		},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.MetricType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseMetricType(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
