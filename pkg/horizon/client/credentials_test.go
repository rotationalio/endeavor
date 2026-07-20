package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
)

// TestCredentialsValidate verifies complete auth-type-specific validation behavior.
func TestCredentialsValidate(t *testing.T) {
	t.Run("MissingDTO", func(t *testing.T) {
		var creds *client.Credentials
		errtest.RequireValidationFields(t, creds.Validate(), "credentials")
	})

	t.Run("Missiclient.t.CustomFieldPath", func(t *testing.T) {
		var creds *client.Credentials
		errtest.RequireValidationFields(t, creds.ValidateFor("integration.credentials"), "integration.credentials")
	})

	t.Run("Blankclient.mFieldPathFallsBackToCredentials", func(t *testing.T) {
		var creds *client.Credentials
		errtest.RequireValidationFields(t, creds.ValidateFor("   "), "credentials")
	})

	t.Run("APIKeyValid", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeAPIKey, APIKey: "secret"}
		require.NoError(t, creds.Validate())
	})

	t.Run("APIKeyValidTrimsWhitespace", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeAPIKey, APIKey: "  secret  "}
		require.NoError(t, creds.Validate())
		require.Equal(t, "secret", creds.APIKey)
	})

	t.Run("MissingAPIKey", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeAPIKey}
		errtest.RequireValidationFields(t, creds.Validate(), "api_key")
	})

	t.Run("TokenValid", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeToken, Token: "token-value"}
		require.NoError(t, creds.Validate())
	})

	t.Run("MissingToken", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeToken}
		errtest.RequireValidationFields(t, creds.Validate(), "token")
	})

	t.Run("BasicValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:     client.AuthTypeBasic,
			Username: "username",
			Password: "password",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("BasicMissingFields", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeBasic}
		errtest.RequireValidationFields(t, creds.Validate(), "username", "password")
	})

	t.Run("OAuth2ClientValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:         client.AuthTypeOAuth2Client,
			ClientID:     "client-id",
			ClientSecret: "client-secret",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2ClientMissingFields", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeOAuth2Client}
		errtest.RequireValidationFields(t, creds.Validate(), "client_id", "client_secret")
	})

	t.Run("OAuth2RefreshValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:         client.AuthTypeOAuth2Refresh,
			RefreshToken: "refresh-token",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2RefreshMissingRefreshToken", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeOAuth2Refresh}
		errtest.RequireValidationFields(t, creds.Validate(), "refresh_token")
	})

	t.Run("OpenAIOrganizationValid", func(t *testing.T) {
		creds := &client.Credentials{
			Type:         client.AuthTypeOpenAIOrganization,
			Organization: "org",
			Project:      "project",
		}
		require.NoError(t, creds.Validate())
	})

	t.Run("OpenAIOrganizationMissingFields", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthTypeOpenAIOrganization}
		errtest.RequireValidationFields(t, creds.Validate(), "organization", "project")
	})

	t.Run("UnknownType", func(t *testing.T) {
		creds := &client.Credentials{}
		require.NoError(t, creds.Validate())
		errtest.RequireValidationFields(t, creds.ValidateFor("credentials"), "type")
	})

	t.Run("UnsupportedType", func(t *testing.T) {
		creds := &client.Credentials{Type: client.AuthType(255)}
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
				Type:   client.AuthTypeAPIKey,
				APIKey: "  secret  ",
			},
			want: &client.Credentials{
				Type:   client.AuthTypeAPIKey,
				APIKey: "secret",
			},
		},
		{
			name: "Token",
			in: &client.Credentials{
				Type:  client.AuthTypeToken,
				Token: "  token-value  ",
			},
			want: &client.Credentials{
				Type:  client.AuthTypeToken,
				Token: "token-value",
			},
		},
		{
			name: "Basic",
			in: &client.Credentials{
				Type:     client.AuthTypeBasic,
				Username: "  user  ",
				Password: "  pass  ",
			},
			want: &client.Credentials{
				Type:     client.AuthTypeBasic,
				Username: "user",
				Password: "pass",
			},
		},
		{
			name: "OAuth2Client",
			in: &client.Credentials{
				Type:         client.AuthTypeOAuth2Client,
				ClientID:     "  client-id  ",
				ClientSecret: "  client-secret  ",
			},
			want: &client.Credentials{
				Type:         client.AuthTypeOAuth2Client,
				ClientID:     "client-id",
				ClientSecret: "client-secret",
			},
		},
		{
			name: "OAuth2Refresh",
			in: &client.Credentials{
				Type:         client.AuthTypeOAuth2Refresh,
				RefreshToken: "  refresh-token  ",
			},
			want: &client.Credentials{
				Type:         client.AuthTypeOAuth2Refresh,
				RefreshToken: "refresh-token",
			},
		},
		{
			name: "OpenAIOrganization",
			in: &client.Credentials{
				Type:         client.AuthTypeOpenAIOrganization,
				Organization: "  org  ",
				Project:      "  project  ",
			},
			want: &client.Credentials{
				Type:         client.AuthTypeOpenAIOrganization,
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
	tests := []*client.Credentials{
		{Type: client.AuthTypeAPIKey, APIKey: "secret"},
		{Type: client.AuthTypeToken, Token: "token"},
		{Type: client.AuthTypeBasic, Username: "username", Password: "password"},
		{Type: client.AuthTypeOAuth2Client, ClientID: "client-id", ClientSecret: "client-secret"},
		{Type: client.AuthTypeOAuth2Refresh, RefreshToken: "refresh-token"},
		{Type: client.AuthTypeOpenAIOrganization, Organization: "organization", Project: "project"},
	}
	for _, tc := range tests {
		t.Run(tc.Type.String(), func(t *testing.T) {
			tc.Clear()
			require.True(t, tc.Zero())
		})
	}
}
