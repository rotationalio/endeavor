package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestComputation(t *testing.T) {
	testCase := &TestCase{
		Name: "Computation",
		Values: []TestEnum{
			enum.ComputationUnknown,
			enum.ComputationFKGL,
			enum.ComputationFRE,
		},
		Strings: []string{
			"unknown",
			"fkgl",
			"fre",
		},
		Unknowns: "unknown",
		ICase:    false,
		ISpace:   false,
		New: func(v uint8) Serializable {
			val := enum.Computation(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseComputation(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
