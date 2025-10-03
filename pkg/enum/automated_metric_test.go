package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestAutomatedMetric(t *testing.T) {
	testCase := &TestCase{
		Name: "AutomatedMetric",
		Values: []TestEnum{
			enum.AutomatedMetricUnknown,
			enum.AutomatedMetricFKGL,
			enum.AutomatedMetricFRE,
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
			val := enum.AutomatedMetric(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseAutomatedMetric(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
