package credentials_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/horizon/provider/auth"
	"go.yaml.in/yaml/v3"
)

// TestStoredCredentialCompatibility checks the pre-migration JSON/YAML field
// names for every credential variant, including complete OAuth token metadata.
func TestStoredCredentialCompatibility(t *testing.T) {
	fixtures := []struct {
		name string
		json string
		yaml string
	}{
		{
			name: "none",
			json: `{"type":"none","expiry":"0001-01-01T00:00:00Z"}`,
			yaml: "type: none\n",
		},
		{
			name: "api key",
			json: `{"type":"api_key","api_key":"secret","expiry":"0001-01-01T00:00:00Z"}`,
			yaml: "type: api_key\napikey: secret\n",
		},
		{
			name: "bearer token",
			json: `{"type":"token","token":"secret","expiry":"0001-01-01T00:00:00Z"}`,
			yaml: "type: token\ntoken: secret\n",
		},
		{
			name: "basic",
			json: `{"type":"basic","username":"user","password":"secret","expiry":"0001-01-01T00:00:00Z"}`,
			yaml: "type: basic\nusername: user\npassword: secret\n",
		},
		{
			name: "oauth client",
			json: `{"type":"oauth2_client","client_id":"client","client_secret":"secret","expiry":"0001-01-01T00:00:00Z"}`,
			yaml: "type: oauth2_client\nclientID: client\nclientSecret: secret\n",
		},
		{
			name: "oauth token",
			json: `{"type":"oauth2_token","access_token":"access","refresh_token":"refresh","token_type":"Bearer","expiry":"2030-01-02T03:04:05Z"}`,
			yaml: "type: oauth2_token\naccessToken: access\nrefreshToken: refresh\ntokenType: Bearer\nexpiry: 2030-01-02T03:04:05Z\n",
		},
		{
			name: "openai organization",
			json: `{"type":"oai_organization","api_key":"secret","organization":"org","project":"project","expiry":"0001-01-01T00:00:00Z"}`,
			yaml: "type: oai_organization\napikey: secret\norganization: org\nproject: project\n",
		},
	}

	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			// Loading and validating an existing secret must not change its JSON data.
			var loaded credentials.Credentials
			require.NoError(t, json.Unmarshal([]byte(fixture.json), &loaded))
			var canonical *auth.Credentials = &loaded
			require.NoError(t, canonical.Validate())
			encoded, err := json.Marshal(canonical)
			require.NoError(t, err)
			require.JSONEq(t, fixture.json, string(encoded))

			// Horizon's YAML decoder must accept the same payload keys as Coffer did.
			var fromYAML credentials.Credentials
			require.NoError(t, yaml.Unmarshal([]byte(fixture.yaml), &fromYAML))
			encoded, err = json.Marshal(&fromYAML)
			require.NoError(t, err)
			require.JSONEq(t, fixture.json, string(encoded))
			yamlBytes, err := yaml.Marshal(canonical)
			require.NoError(t, err)
			require.YAMLEq(t, fixture.yaml, string(yamlBytes))
		})
	}
}

// TestCredentialConfigValidation covers the gaps between environment validation
// and normalized runtime credentials without mutating the source configuration.
func TestCredentialConfigValidation(t *testing.T) {
	fixtures := []struct {
		name   string
		config credentials.Config
		valid  bool
	}{
		{name: "unset", valid: true},
		{name: "explicit no auth", config: credentials.Config{Type: "none"}, valid: true},
		{name: "unknown auth", config: credentials.Config{Type: "unknown"}},
		{name: "missing auth type", config: credentials.Config{APIKey: "secret"}},
		{name: "whitespace secret", config: credentials.Config{Type: "api_key", APIKey: "  "}},
		{name: "organization missing key", config: credentials.Config{Type: "oai_organization", Organization: "org", Project: "project"}},
		{name: "normalized key", config: credentials.Config{Type: "api_key", APIKey: "  secret  "}, valid: true},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			before := fixture.config
			err := fixture.config.Validate("credentials")
			if fixture.valid {
				require.NoError(t, err)
				require.NoError(t, fixture.config.Credentials().Validate())
			} else {
				require.Error(t, err)
			}
			require.Equal(t, before, fixture.config)
		})
	}
}
