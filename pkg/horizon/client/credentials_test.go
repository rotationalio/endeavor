package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
)

// TestCredentialsValidate verifies complete auth-type-specific validation behavior.
func TestCredentialsValidate(t *testing.T) {
	t.Run("MissingDTO", func(t *testing.T) {
		var creds *client.Credentials
		errtest.RequireValidationFields(t, creds.Validate(), "credentials")
	})

	t.Run("MissingDTOCustomFieldPath", func(t *testing.T) {
		var creds *client.Credentials
		errtest.RequireValidationFields(t, creds.ValidateFor("integration.credentials"), "integration.credentials")
	})

	t.Run("BlankCustomFieldPathFallsBackToCredentials", func(t *testing.T) {
		var creds *client.Credentials
		errtest.RequireValidationFields(t, creds.ValidateFor("   "), "credentials")
	})

	t.Run("APIKeyValid", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeAPIKey, APIKey: "secret"}
		require.NoError(t, creds.Validate())
	})

	t.Run("APIKeyValidTrimsWhitespace", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeAPIKey, APIKey: "  secret  "}
		require.NoError(t, creds.Validate())
		require.Equal(t, "secret", creds.APIKey)
	})

	t.Run("MissingAPIKey", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeAPIKey}
		errtest.RequireValidationFields(t, creds.Validate(), "api_key")
	})

	t.Run("TokenValid", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeToken, Token: "token-value"}
		require.NoError(t, creds.Validate())
	})

	t.Run("MissingToken", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeToken}
		errtest.RequireValidationFields(t, creds.Validate(), "token")
	})

	t.Run("BasicValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:     auth.AuthTypeBasic,
			Username: "username",
			Password: "password",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("BasicMissingFields", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeBasic}
		errtest.RequireValidationFields(t, creds.Validate(), "username", "password")
	})

	t.Run("OAuth2ClientValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:         auth.AuthTypeOAuth2Client,
			ClientID:     "client-id",
			ClientSecret: "client-secret",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2ClientMissingFields", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeOAuth2Client}
		errtest.RequireValidationFields(t, creds.Validate(), "client_id", "client_secret")
	})

	t.Run("OAuth2RefreshValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:         auth.AuthTypeOAuth2Refresh,
			RefreshToken: "refresh-token",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2RefreshMissingRefreshToken", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeOAuth2Refresh}
		errtest.RequireValidationFields(t, creds.Validate(), "refresh_token")
	})

	t.Run("OpenAIOrganizationValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:         auth.AuthTypeOpenAIOrganization,
			Organization: "org",
			Project:      "project",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OpenAIOrganizationMissingFields", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthTypeOpenAIOrganization}
		errtest.RequireValidationFields(t, creds.Validate(), "organization", "project")
	})

	t.Run("UnknownType", func(t *testing.T) {
		creds := &client.Credentials{}
		require.NoError(t, creds.Validate())
		errtest.RequireValidationFields(t, creds.ValidateFor("credentials"), "type")
	})

	t.Run("UnsupportedType", func(t *testing.T) {
		creds := &client.Credentials{Type: auth.AuthType(255)}
		errtest.RequireValidationFields(t, creds.Validate(), "type")
	})
}

// TestCredentialsNormalize verifies trim behavior across auth-type fields.
func TestCredentialsNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   *client.Credentials
		want *client.Credentials
	}{
		{
			name: "APIKey",
			in: &client.Credentials{
				Type:   auth.AuthTypeAPIKey,
				APIKey: "  secret  ",
			},
			want: &client.Credentials{
				Type:   auth.AuthTypeAPIKey,
				APIKey: "secret",
			},
		},
		{
			name: "Token",
			in: &client.Credentials{
				Type:  auth.AuthTypeToken,
				Token: "  token-value  ",
			},
			want: &client.Credentials{
				Type:  auth.AuthTypeToken,
				Token: "token-value",
			},
		},
		{
			name: "Basic",
			in: &client.Credentials{
				Type:     auth.AuthTypeBasic,
				Username: "  user  ",
				Password: "  pass  ",
			},
			want: &client.Credentials{
				Type:     auth.AuthTypeBasic,
				Username: "user",
				Password: "pass",
			},
		},
		{
			name: "OAuth2Client",
			in: &client.Credentials{
				Type:         auth.AuthTypeOAuth2Client,
				ClientID:     "  client-id  ",
				ClientSecret: "  client-secret  ",
			},
			want: &client.Credentials{
				Type:         auth.AuthTypeOAuth2Client,
				ClientID:     "client-id",
				ClientSecret: "client-secret",
			},
		},
		{
			name: "OAuth2Refresh",
			in: &client.Credentials{
				Type:         auth.AuthTypeOAuth2Refresh,
				RefreshToken: "  refresh-token  ",
			},
			want: &client.Credentials{
				Type:         auth.AuthTypeOAuth2Refresh,
				RefreshToken: "refresh-token",
			},
		},
		{
			name: "OpenAIOrganization",
			in: &client.Credentials{
				Type:         auth.AuthTypeOpenAIOrganization,
				Organization: "  org  ",
				Project:      "  project  ",
			},
			want: &client.Credentials{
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
