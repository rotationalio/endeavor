package credentials_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/x/validation"
	"golang.org/x/oauth2"
)

func TestCredentialsValidate(t *testing.T) {
	t.Run("MissingDTO", func(t *testing.T) {
		var creds *credentials.Credentials
		validation.RequireValidationFields(t, creds.Validate(), "credentials")
	})

	t.Run("MissingDTOCustomFieldPath", func(t *testing.T) {
		var creds *credentials.Credentials
		validation.RequireValidationFields(t, creds.ValidateFor("integration.credentials"), "integration.credentials")
	})

	t.Run("BlankCustomFieldPathFallsBackToCredentials", func(t *testing.T) {
		var creds *credentials.Credentials
		validation.RequireValidationFields(t, creds.ValidateFor("   "), "credentials")
	})

	t.Run("APIKeyValid", func(t *testing.T) {
		creds := credentials.APIKey("secret")
		require.NoError(t, creds.Validate())
	})

	t.Run("APIKeyValidTrimsWhitespace", func(t *testing.T) {
		creds := credentials.APIKey("  secret  ")
		require.NoError(t, creds.Validate())
		key, err := creds.APIKey()
		require.NoError(t, err)
		require.Equal(t, "secret", key)
	})

	t.Run("MissingAPIKey", func(t *testing.T) {
		creds := credentials.APIKey("")
		validation.RequireValidationFields(t, creds.Validate(), "api_key")
	})

	t.Run("TokenValid", func(t *testing.T) {
		creds := credentials.Token("token-value")
		require.NoError(t, creds.Validate())
	})

	t.Run("MissingToken", func(t *testing.T) {
		creds := credentials.Token("")
		validation.RequireValidationFields(t, creds.Validate(), "token")
	})

	t.Run("BasicValid", func(t *testing.T) {
		creds := credentials.Basic("username", "password")
		require.NoError(t, creds.Validate())
	})

	t.Run("BasicMissingFields", func(t *testing.T) {
		creds := credentials.Basic("", "")
		validation.RequireValidationFields(t, creds.Validate(), "username", "password")
	})

	t.Run("OAuth2ClientValid", func(t *testing.T) {
		creds := credentials.OAuth2Client("client-id", "client-secret")
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2ClientMissingFields", func(t *testing.T) {
		creds := credentials.OAuth2Client("", "")
		validation.RequireValidationFields(t, creds.Validate(), "client_id", "client_secret")
	})

	t.Run("OAuth2TokenValid", func(t *testing.T) {
		creds := credentials.OAuth2Token(&oauth2.Token{AccessToken: "access-token", RefreshToken: "refresh-token"})
		require.NoError(t, creds.Validate())
	})

	t.Run("OAuth2TokenMissingAccessToken", func(t *testing.T) {
		creds := credentials.OAuth2Token(&oauth2.Token{RefreshToken: "refresh-token"})
		validation.RequireValidationFields(t, creds.Validate(), "access_token")
	})

	t.Run("OpenAIOrganizationValid", func(t *testing.T) {
		creds := credentials.OpenAIOrganization("key", "org", "project")
		require.NoError(t, creds.Validate())
	})

	t.Run("OpenAIOrganizationMissingFields", func(t *testing.T) {
		creds := credentials.OpenAIOrganization("key", "", "")
		validation.RequireValidationFields(t, creds.Validate(), "organization", "project")
	})

	t.Run("UnknownType", func(t *testing.T) {
		creds := &credentials.Credentials{}
		require.NoError(t, creds.Validate())
		validation.RequireValidationFields(t, creds.ValidateFor("credentials"), "type")
	})

	t.Run("UnsupportedType", func(t *testing.T) {
		var creds credentials.Credentials
		require.Error(t, json.Unmarshal([]byte(`{"type":"unsupported"}`), &creds))
	})
}

func TestCredentialsNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   *credentials.Credentials
		want *credentials.Credentials
	}{
		{
			name: "APIKey",
			in:   credentials.APIKey("  secret  "),
			want: credentials.APIKey("secret"),
		},
		{
			name: "Token",
			in:   credentials.Token("  token-value  "),
			want: credentials.Token("token-value"),
		},
		{
			name: "Basic",
			in:   credentials.Basic("  user  ", "  pass  "),
			want: credentials.Basic("user", "pass"),
		},
		{
			name: "OAuth2Client",
			in:   credentials.OAuth2Client("  client-id  ", "  client-secret  "),
			want: credentials.OAuth2Client("client-id", "client-secret"),
		},
		{
			name: "OAuth2Token",
			in:   credentials.OAuth2Token(&oauth2.Token{AccessToken: "  access-token  ", RefreshToken: "  refresh-token  ", TokenType: "  Bearer  "}),
			want: credentials.OAuth2Token(&oauth2.Token{AccessToken: "access-token", RefreshToken: "refresh-token", TokenType: "Bearer"}),
		},
		{
			name: "OpenAIOrganization",
			in:   credentials.OpenAIOrganization("  key  ", "  org  ", "  project  "),
			want: credentials.OpenAIOrganization("key", "org", "project"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.Normalize()
			require.Equal(t, tc.want.Type(), tc.in.Type())
			assertCredentialFieldsEqual(t, tc.want, tc.in)
		})
	}
}

func TestCredentialsType(t *testing.T) {
	require.Equal(t, auth.TypeAPIKey, credentials.APIKey("k").Type())
	require.Equal(t, auth.TypeUnknown, (*credentials.Credentials)(nil).Type())
}

func TestCredentialsJSONRoundTrip(t *testing.T) {
	orig := credentials.OpenAIOrganization("key", "org", "project")
	data, err := json.Marshal(orig)
	require.NoError(t, err)

	var got credentials.Credentials
	require.NoError(t, json.Unmarshal(data, &got))
	require.Equal(t, orig.Type(), got.Type())

	key, org, project, err := got.OpenAIOrganization()
	require.NoError(t, err)
	wantKey, wantOrg, wantProject, err := orig.OpenAIOrganization()
	require.NoError(t, err)
	require.Equal(t, wantKey, key)
	require.Equal(t, wantOrg, org)
	require.Equal(t, wantProject, project)
}

func assertCredentialFieldsEqual(t *testing.T, want, got *credentials.Credentials) {
	t.Helper()

	switch want.Type() {
	case auth.TypeAPIKey:
		wantKey, err := want.APIKey()
		require.NoError(t, err)
		gotKey, err := got.APIKey()
		require.NoError(t, err)
		require.Equal(t, wantKey, gotKey)
	case auth.TypeToken:
		wantToken, err := want.Token()
		require.NoError(t, err)
		gotToken, err := got.Token()
		require.NoError(t, err)
		require.Equal(t, wantToken, gotToken)
	case auth.TypeBasic:
		wantUser, wantPass, err := want.Basic()
		require.NoError(t, err)
		gotUser, gotPass, err := got.Basic()
		require.NoError(t, err)
		require.Equal(t, wantUser, gotUser)
		require.Equal(t, wantPass, gotPass)
	case auth.TypeOAuth2Client:
		wantID, wantSecret, err := want.OAuth2Client()
		require.NoError(t, err)
		gotID, gotSecret, err := got.OAuth2Client()
		require.NoError(t, err)
		require.Equal(t, wantID, gotID)
		require.Equal(t, wantSecret, gotSecret)
	case auth.TypeOAuth2Token:
		wantToken, err := want.OAuth2Token()
		require.NoError(t, err)
		gotToken, err := got.OAuth2Token()
		require.NoError(t, err)
		require.Equal(t, wantToken, gotToken)
	case auth.TypeOpenAIOrganization:
		wantKey, wantOrg, wantProject, err := want.OpenAIOrganization()
		require.NoError(t, err)
		gotKey, gotOrg, gotProject, err := got.OpenAIOrganization()
		require.NoError(t, err)
		require.Equal(t, wantKey, gotKey)
		require.Equal(t, wantOrg, gotOrg)
		require.Equal(t, wantProject, gotProject)
	}
}
