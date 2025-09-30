package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestTaskStatus(t *testing.T) {
	testCase := &TestCase{
		Name: "TaskStatus",
		Values: []TestEnum{
			enum.TaskStatusUnknown,
			enum.TaskStatusCreated,
			enum.TaskStatusRunning,
			enum.TaskStatusCompleted,
			enum.TaskStatusFailed,
			enum.TaskStatusCancelled,
		},
		Strings:  []string{"unknown", "created", "running", "completed", "failed", "cancelled"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.TaskStatus(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseTaskStatus(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
