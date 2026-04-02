package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestRoleType(t *testing.T) {
	testCase := &TestCase{
		Name: "RoleType",
		Values: []TestEnum{
			enum.RoleTypeUnknown,
			enum.RoleTypeSystem,
			enum.RoleTypeUser,
			enum.RoleTypeAssistant,
			enum.RoleTypeTool,
			enum.RoleTypeDeveloper,
		},
		Strings:  []string{"unknown", "system", "user", "assistant", "tool", "developer"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.RoleType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseRoleType(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
