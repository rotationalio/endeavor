package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestClient(t *testing.T) {
	testCase := &TestCase{
		Name: "Client",
		Values: []TestEnum{
			enum.ClientTypeUnknown,
			enum.ClientTypeMCP,
			enum.ClientTypeInference,
		},
		Strings:  []string{"unknown", "mcp", "inference"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.ClientType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseClient(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
