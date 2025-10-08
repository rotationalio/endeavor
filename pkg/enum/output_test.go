package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestOutputType(t *testing.T) {
	testCase := &TestCase{
		Name: "OutputType",
		Values: []TestEnum{
			enum.OutputTypeUnknown,
			enum.OutputTypeText,
			enum.OutputTypeMarkdown,
			enum.OutputTypeJSON,
			enum.OutputTypeXML,
			enum.OutputTypeCSV,
			enum.OutputTypeHTML,
			enum.OutputTypeYAML,
		},
		Strings: []string{
			"unknown", "text", "markdown", "json", "xml", "csv", "html", "yaml",
		},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.OutputType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseOutputType(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
