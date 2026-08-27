package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
)

// The dynamic registration request has the expected wire shape and the
// response contains the required client fields.
func TestRegisterClient_sendsRegistrationRequest(t *testing.T) {
	// Arrange a provider endpoint that captures the registration payload.
	var request internalRegistrationRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "application/json", r.Header.Get("Content-Type"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"client_id":                  "client-123",
			"client_secret":              "secret-123",
			"token_endpoint_auth_method": "client_secret_basic",
		}))
	}))
	defer server.Close()

	// Register against the test endpoint.
	result, err := registerClient(
		context.Background(),
		testOAuthClient(),
		ProviderMetadata{RegistrationEndpoint: server.URL},
		ClientConfig{RedirectURL: "https://endeavor.example/oauth/callback"},
		types.GrantTypeAuthorizationCode,
		types.TokenEndpointAuthMethodBasic,
	)

	// Assert the response mapping and the exact request fields.
	require.NoError(t, err)
	require.Equal(t, "client-123", result.ClientID)
	require.Equal(t, "secret-123", result.ClientSecret)
	require.Equal(t, "client_secret_basic", result.TokenEndpointAuthMethod)
	require.Equal(t, []string{"authorization_code"}, request.GrantTypes)
	require.Equal(t, []string{"code"}, request.ResponseTypes)
	require.Equal(t, []string{"https://endeavor.example/oauth/callback"}, request.RedirectURIs)
	require.Equal(t, "client_secret_basic", request.TokenEndpointAuthMethod)
}

// Registration fails before any HTTP request when the provider has no
// endpoint.
func TestRegisterClient_requiresRegistrationEndpoint(t *testing.T) {
	// No endpoint means no request should be possible.
	_, err := registerClient(
		context.Background(),
		testOAuthClient(),
		ProviderMetadata{},
		ClientConfig{},
		types.GrantTypeAuthorizationCode,
		types.TokenEndpointAuthMethodBasic,
	)
	require.ErrorIs(t, err, errors.ErrOAuthRegistrationRequired)
}

// Failed or malformed provider responses do not produce usable credentials.
func TestRegisterClient_rejectsInvalidProviderResponses(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		target  error
	}{
		{
			name: "non-success status",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "provider unavailable", http.StatusBadGateway)
			},
			target: errors.ErrOAuthDynamicRegistration,
		},
		{
			name: "registration rejected",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "registration disabled", http.StatusForbidden)
			},
			target: errors.ErrOAuthRegistrationRequired,
		},
		{
			name: "malformed JSON",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte("{"))
			},
			target: errors.ErrOAuthDynamicRegistration,
		},
		{
			name: "missing client ID",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"client_secret":"secret"}`))
			},
			target: errors.ErrOAuthDynamicRegistration,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use one provider response per failure mode.
			server := httptest.NewServer(tt.handler)
			defer server.Close()
			_, err := registerClient(context.Background(),
				testOAuthClient(),
				ProviderMetadata{RegistrationEndpoint: server.URL},
				ClientConfig{RedirectURL: "https://endeavor.example/callback"},
				types.GrantTypeAuthorizationCode,
				types.TokenEndpointAuthMethodBasic,
			)

			// Every invalid response is classified as dynamic-registration
			// failure while retaining its underlying detail.
			require.ErrorIs(t, err, tt.target)
		})
	}
}

// internalRegistrationRequest mirrors the named wire request so the test can
// assert its wire shape without coupling the public test package to internal
// implementation details.
type internalRegistrationRequest struct {
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
}
