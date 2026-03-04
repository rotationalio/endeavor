package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestReviewStatus(t *testing.T) {
	testCase := &TestCase{
		Name: "ReviewStatus",
		Values: []TestEnum{
			enum.ReviewStatusUnknown,
			enum.ReviewStatusInvited,
			enum.ReviewStatusStarted,
			enum.ReviewStatusInProgress,
			enum.ReviewStatusCompleted,
			enum.ReviewStatusArchived,
		},
		Strings: []string{
			"unknown", "invited", "started", "in progress", "completed", "archived",
		},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.ReviewStatus(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseReviewStatus(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
