package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestNotificationSubject(t *testing.T) {
	testCase := &TestCase{
		Name: "NotificationSubject",
		Values: []TestEnum{
			enum.NotificationReferenceUnknown,
			enum.NotificationReferenceAgent,
			enum.NotificationReferenceTask,
			enum.NotificationReferenceExperiment,
		},
		Strings: []string{
			"unknown", "agents", "tasks", "experiments",
		},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.NotificationReference(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseNotificationReference(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}

func TestNotificationType(t *testing.T) {
	testCase := &TestCase{
		Name: "NotificationType",
		Values: []TestEnum{
			enum.NotificationTypeUnknown,
			enum.NotificationTypeReviewRequest,
			enum.NotificationTypeReviewResponse,
			enum.NotificationTypeReviewAccepted,
			enum.NotificationTypeReviewRejected,
		},
		Strings: []string{
			"unknown", "review_request", "review_response", "review_accepted", "review_rejected",
		},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.NotificationType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseNotificationType(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
