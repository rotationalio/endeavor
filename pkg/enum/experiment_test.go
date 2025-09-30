package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestExperimentStatus(t *testing.T) {
	testCase := &TestCase{
		Name: "ExperimentStatus",
		Values: []TestEnum{
			enum.ExperimentStatusUnknown,
			enum.ExperimentStatusDraft,
			enum.ExperimentStatusReady,
			enum.ExperimentStatusActive,
			enum.ExperimentStatusReview,
			enum.ExperimentStatusCompleted,
			enum.ExperimentStatusError,
			enum.ExperimentStatusArchived,
		},
		Strings:  []string{"unknown", "draft", "ready", "active", "review", "completed", "error", "archived"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.ExperimentStatus(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseExperimentStatus(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
