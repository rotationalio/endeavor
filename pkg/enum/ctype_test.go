package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestContentType(t *testing.T) {
	testCase := &TestCase{
		Name: "ContentType",
		Values: []TestEnum{
			enum.ContentTypeUnknown,
			enum.ContentTypeGeneration,
			enum.ContentTypeExperiment,
		},
		Strings:  []string{"unknown", "generation", "experiment"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.ContentType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseContentType(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
