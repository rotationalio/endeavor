package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestTemplateFormat(t *testing.T) {
	testCase := &TestCase{
		Name: "TemplateFormat",
		Values: []TestEnum{
			enum.TemplateFormatUnknown,
			enum.TemplateFormatSprintf,
			enum.TemplateFormatJinja,
			enum.TemplateFormatGo,
		},
		Strings:  []string{"unknown", "sprintf", "jinja", "go"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.TemplateFormat(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseTemplateFormat(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
