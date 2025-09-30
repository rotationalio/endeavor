package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestDataType(t *testing.T) {
	testCase := &TestCase{
		Name: "DataType",
		Values: []TestEnum{
			enum.DataTypeUnknown,
			enum.DataTypeBoolean,
			enum.DataTypeUInt,
			enum.DataTypeInt,
			enum.DataTypeFloat,
			enum.DataTypeString,
			enum.DataTypeDate,
			enum.DataTypeDocument,
		},
		Strings:  []string{"unknown", "boolean", "uint", "int", "float", "string", "date", "document"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.DataType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseDataType(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
