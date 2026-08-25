package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
)

// The RFC 8414 fallback is converted into the common ProviderMetadata
// representation.
func TestDiscoverProvider_genericOAuthMetadata(t *testing.T) {
	// Serve only the generic OAuth metadata document so the OIDC attempt falls
	// through to the RFC 8414 path.
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/oauth-authorization-server" {
			http.NotFound(w, r)
			return
		}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                server.URL,
			"authorization_endpoint":                server.URL + "/authorize",
			"token_endpoint":                        server.URL + "/token",
			"registration_endpoint":                 server.URL + "/register",
			"grant_types_supported":                 []string{"authorization_code"},
			"token_endpoint_auth_methods_supported": []string{"client_secret_basic"},
		}))
	}))
	defer server.Close()

	// Resolve metadata and assert the common representation.
	metadata, err := discoverProvider(context.Background(), server.URL, testOAuthPolicy(), testOAuthClient())
	require.NoError(t, err)
	require.Equal(t, server.URL+"/authorize", metadata.AuthorizationEndpoint)
	require.Equal(t, server.URL+"/token", metadata.TokenEndpoint)
	require.Equal(t, server.URL+"/register", metadata.RegistrationEndpoint)
	require.Equal(t, []string{"authorization_code"}, metadata.GrantTypesSupported)
	require.Equal(t, []string{"client_secret_basic"}, metadata.TokenEndpointAuthMethodsSupported)
}

// The primary CoreOS OIDC discovery path validates the issuer and preserves
// registration claims.
func TestDiscoverProvider_oidcMetadata(t *testing.T) {
	// Serve a valid OIDC document with the issuer and claims used by the
	// production discovery path.
	server := httptest.NewServer(nil)
	defer server.Close()

	// The handler is installed after the server URL exists so CoreOS receives
	// metadata whose issuer exactly matches the discovery URL.
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                server.URL,
			"authorization_endpoint":                server.URL + "/authorize",
			"token_endpoint":                        server.URL + "/token",
			"jwks_uri":                              server.URL + "/keys",
			"registration_endpoint":                 server.URL + "/register",
			"grant_types_supported":                 []string{"authorization_code"},
			"token_endpoint_auth_methods_supported": []string{"client_secret_basic"},
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
		}))
	})

	// Resolve through CoreOS and verify the mapped provider metadata.
	metadata, err := discoverProvider(context.Background(), server.URL, testOAuthPolicy(), testOAuthClient())
	require.NoError(t, err)
	require.Equal(t, server.URL, metadata.Issuer)
	require.Equal(t, server.URL+"/authorize", metadata.AuthorizationEndpoint)
	require.Equal(t, server.URL+"/token", metadata.TokenEndpoint)
	require.Equal(t, server.URL+"/register", metadata.RegistrationEndpoint)
	require.Equal(t, []string{"authorization_code"}, metadata.GrantTypesSupported)
	require.Equal(t, []string{"client_secret_basic"}, metadata.TokenEndpointAuthMethodsSupported)
}

// Discovery refuses metadata that cannot support authorization-code exchanges.
func TestDiscoverProvider_rejectsIncompleteMetadata(t *testing.T) {
	// Serve metadata that lacks the required authorization endpoints.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/oauth-authorization-server" {
			_, _ = w.Write([]byte(`{"issuer":"https://issuer.example"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	// The incomplete document must be rejected.
	_, err := discoverProvider(context.Background(), server.URL, testOAuthPolicy(), testOAuthClient())
	require.ErrorIs(t, err, errors.ErrOAuthDiscovery)
}
