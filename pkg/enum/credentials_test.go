package enum_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestCredentialsType(t *testing.T) {
	testCase := &TestCase{
		Name: "CredentialsType",
		Values: []TestEnum{
			enum.CredentialsTypeUnknown,
			enum.CredentialsTypeAPIKey,
			enum.CredentialsTypeToken,
			enum.CredentialsTypeBasic,
			enum.CredentialsTypeOAuth2Client,
			enum.CredentialsTypeOAuth2Refresh,
		},
		Strings:  []string{"unknown", "api_key", "token", "basic", "oauth2_client", "oauth2_refresh"},
		Unknowns: "unknown",
		ICase:    true,
		ISpace:   true,
		New: func(v uint8) Serializable {
			val := enum.CredentialsType(v)
			return &val
		},
		Parse: func(v any) (TestEnum, error) {
			return enum.ParseCredentialsType(v)
		},
	}

	t.Run("String", testCase.TestString)
	t.Run("StringBounds", testCase.TestStringBounds)
	t.Run("Parse", testCase.TestParse)
	t.Run("JSON", testCase.TestJSON)
	t.Run("Database", testCase.TestDatabase)
}
