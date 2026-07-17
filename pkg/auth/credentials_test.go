package auth_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/auth"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
)

// TestCredentialsValidate verifies complete auth-type-specific validation behavior.
func TestCredentialsValidate(t *testing.T) {
	t.Run("MissingDTO", func(t *testing.T) {
		var creds *auth.Credentials
		errtest.RequireValidationFields(t, creds.Validate(), "credentials")
	})

	t.Run("MissingDTOCustomFieldPath", func(t *testing.T) {
		var creds *auth.Credentials
		errtest.RequireValidationFields(t, creds.ValidateFor("integration.credentials"), "integration.credentials")
	})

	t.Run("BlankCustomFieldPathFallsBackToCredentials", func(t *testing.T) {
		var creds *auth.Credentials
		errtest.RequireValidationFields(t, creds.ValidateFor("   "), "credentials")
	})

	t.Run("APIKeyValid", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeAPIKey, APIKey: "secret"}
		require.NoError(t, creds.Validate())
	})

	t.Run("APIKeyValidTrimsWhitespace", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeAPIKey, APIKey: "  secret  "}
		require.NoError(t, creds.Validate())
		require.Equal(t, "secret", creds.APIKey)
	})

	t.Run("MissingAPIKey", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeAPIKey}
		errtest.RequireValidationFields(t, creds.Validate(), "api_key")
	})

	t.Run("TokenValid", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeToken, Token: "token-value"}
		require.NoError(t, creds.Validate())
	})

	t.Run("MissingToken", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeToken}
		errtest.RequireValidationFields(t, creds.Validate(), "token")
	})

	t.Run("BasicValid", func(t *testing.T) {
		creds := &auth.Credentials{
			Type:     auth.AuthTypeBasic,
			Username: "username",
			Password: "password",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("BasicMissingFields", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeBasic}
		errtest.RequireValidationFields(t, creds.Validate(), "username", "password")
	})

	t.Run("OAuth2ClientValid", func(t *testing.T) {
		creds := &auth.Credentials{
			Type:         auth.AuthTypeOAuth2Client,
			ClientID:     "client-id",
			ClientSecret: "client-secret",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2ClientMissingFields", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeOAuth2Client}
		errtest.RequireValidationFields(t, creds.Validate(), "client_id", "client_secret")
	})

	t.Run("OAuth2RefreshValid", func(t *testing.T) {
		creds := &auth.Credentials{
			Type:         auth.AuthTypeOAuth2Refresh,
			RefreshToken: "refresh-token",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2RefreshMissingRefreshToken", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeOAuth2Refresh}
		errtest.RequireValidationFields(t, creds.Validate(), "refresh_token")
	})

	t.Run("OpenAIOrganizationValid", func(t *testing.T) {
		creds := &auth.Credentials{
			Type:         auth.AuthTypeOpenAIOrganization,
			Organization: "org",
			Project:      "project",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OpenAIOrganizationMissingFields", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthTypeOpenAIOrganization}
		errtest.RequireValidationFields(t, creds.Validate(), "organization", "project")
	})

	t.Run("UnknownType", func(t *testing.T) {
		creds := &auth.Credentials{}
		require.NoError(t, creds.Validate())
		errtest.RequireValidationFields(t, creds.ValidateFor("credentials"), "type")
	})

	t.Run("UnsupportedType", func(t *testing.T) {
		creds := &auth.Credentials{Type: auth.AuthType(255)}
		errtest.RequireValidationFields(t, creds.Validate(), "type")
	})
}

// TestCredentialsNormalize verifies trim behavior across auth-type fields.
func TestCredentialsNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   *auth.Credentials
		want *auth.Credentials
	}{
		{
			name: "APIKey",
			in: &auth.Credentials{
				Type:   auth.AuthTypeAPIKey,
				APIKey: "  secret  ",
			},
			want: &auth.Credentials{
				Type:   auth.AuthTypeAPIKey,
				APIKey: "secret",
			},
		},
		{
			name: "Token",
			in: &auth.Credentials{
				Type:  auth.AuthTypeToken,
				Token: "  token-value  ",
			},
			want: &auth.Credentials{
				Type:  auth.AuthTypeToken,
				Token: "token-value",
			},
		},
		{
			name: "Basic",
			in: &auth.Credentials{
				Type:     auth.AuthTypeBasic,
				Username: "  user  ",
				Password: "  pass  ",
			},
			want: &auth.Credentials{
				Type:     auth.AuthTypeBasic,
				Username: "user",
				Password: "pass",
			},
		},
		{
			name: "OAuth2Client",
			in: &auth.Credentials{
				Type:         auth.AuthTypeOAuth2Client,
				ClientID:     "  client-id  ",
				ClientSecret: "  client-secret  ",
			},
			want: &auth.Credentials{
				Type:         auth.AuthTypeOAuth2Client,
				ClientID:     "client-id",
				ClientSecret: "client-secret",
			},
		},
		{
			name: "OAuth2Refresh",
			in: &auth.Credentials{
				Type:         auth.AuthTypeOAuth2Refresh,
				RefreshToken: "  refresh-token  ",
			},
			want: &auth.Credentials{
				Type:         auth.AuthTypeOAuth2Refresh,
				RefreshToken: "refresh-token",
			},
		},
		{
			name: "OpenAIOrganization",
			in: &auth.Credentials{
				Type:         auth.AuthTypeOpenAIOrganization,
				Organization: "  org  ",
				Project:      "  project  ",
			},
			want: &auth.Credentials{
				Type:         auth.AuthTypeOpenAIOrganization,
				Organization: "org",
				Project:      "project",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.Normalize()
			require.Equal(t, tc.want, tc.in)
		})
	}
}

func TestClear(t *testing.T) {
	tests := []*auth.Credentials{
		{Type: auth.AuthTypeAPIKey, APIKey: "secret"},
		{Type: auth.AuthTypeToken, Token: "token"},
		{Type: auth.AuthTypeBasic, Username: "username", Password: "password"},
		{Type: auth.AuthTypeOAuth2Client, ClientID: "client-id", ClientSecret: "client-secret"},
		{Type: auth.AuthTypeOAuth2Refresh, RefreshToken: "refresh-token"},
		{Type: auth.AuthTypeOpenAIOrganization, Organization: "organization", Project: "project"},
	}
	for _, tc := range tests {
		t.Run(tc.Type.String(), func(t *testing.T) {
			tc.Clear()
			require.True(t, tc.Zero())
		})
	}
}
