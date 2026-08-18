package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
)

// Manual registration uses the supplied credentials and creates both the
// reusable client record and the owner's grant.
func TestConfigure_manualRegistrationPersistsClientAndGrant(t *testing.T) {
	// Arrange a provider, owner, and empty persistence layer.
	server := newOAuthProviderServer(t)
	defer server.Close()
	owner := testOwner()
	storage := newFakeStorage()

	// Configure using manual credentials.
	err := NewFlowManager(storage, newFakeFlowStore()).Configure(context.Background(), owner, ClientConfig{
		Issuer:                  server.URL,
		ClientID:                "manual-client",
		ClientSecret:            "manual-secret",
		RedirectURL:             "https://endeavor.example/oauth/callback",
		Resource:                "mcp",
		Scopes:                  []string{"openid", "mcp"},
		Registration:            types.RegistrationTypeManual,
		GrantType:               GrantTypeAuthorizationCode,
		TokenEndpointAuthMethod: TokenEndpointAuthMethodBasic,
	})

	// Assert both persisted records and their relationship.
	require.NoError(t, err)
	require.Len(t, storage.savedClients, 1)
	require.Equal(t, "manual-client", storage.savedClients[0].Key.ClientID)
	require.Len(t, storage.savedGrants, 1)
	require.Equal(t, "mcp", storage.savedGrants[0].Key.Resource)
	require.Equal(t, storage.savedClients[0].ID, storage.savedGrants[0].OAuthClientID)
}

// An existing registration is reused instead of dynamically registering a
// second client.
func TestConfigure_reusesExistingClientAndGrant(t *testing.T) {
	// Arrange an existing dynamic client and its owner grant.
	server := newOAuthProviderServer(t)
	defer server.Close()
	owner := testOwner()
	client := testClient(server.URL)
	client.Key.ClientID = "existing-client"
	client.Key.Registration = types.RegistrationTypeDynamic
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		ID:            client.ID,
		Key:           key,
		OAuthClientID: client.ID,
		GrantType:     GrantTypeAuthorizationCode,
	}

	// Configure without a client ID so lookup must use issuer and registration
	// mode.
	err := NewFlowManager(storage, newFakeFlowStore()).Configure(context.Background(), owner, ClientConfig{
		Issuer:       server.URL,
		Resource:     "mcp",
		Registration: types.RegistrationTypeDynamic,
	})

	// Assert that the existing client and grant identities were preserved.
	require.NoError(t, err)
	require.Len(t, storage.savedClients, 1)
	require.Equal(t, client.ID, storage.savedClients[0].ID)
	require.Len(t, storage.savedGrants, 1)
	require.Equal(t, client.ID, storage.savedGrants[0].ID)
	require.Equal(t, client.ID, storage.savedGrants[0].OAuthClientID)
}

// The full dynamic path runs from discovery through registration and grant
// persistence.
func TestConfigure_dynamicRegistrationPersistsReturnedClient(t *testing.T) {
	// Arrange a provider that advertises dynamic registration and records
	// whether the endpoint is called.
	var registrationCalls int
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			http.NotFound(w, r)
		case "/.well-known/oauth-authorization-server":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":                 "unused",
				"authorization_endpoint": server.URL + "/authorize",
				"token_endpoint":         server.URL + "/token",
				"registration_endpoint":  server.URL + "/register",
			})
		case "/register":
			registrationCalls++
			_ = json.NewEncoder(w).Encode(map[string]string{
				"client_id":     "dynamic-client",
				"client_secret": "dynamic-secret",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	owner := testOwner()
	storage := newFakeStorage()

	// No client exists, so Configure must use dynamic registration.
	err := NewFlowManager(storage, newFakeFlowStore()).Configure(context.Background(), owner, ClientConfig{
		Issuer:       server.URL,
		RedirectURL:  "https://endeavor.example/oauth/callback",
		Resource:     "mcp",
		Registration: types.RegistrationTypeDynamic,
	})

	// Assert the returned registration became the saved client and grant.
	require.NoError(t, err)
	require.Equal(t, 1, registrationCalls)
	require.Len(t, storage.savedClients, 1)
	require.Equal(t, "dynamic-client", storage.savedClients[0].Key.ClientID)
	require.Len(t, storage.savedGrants, 1)
	require.Equal(t, storage.savedClients[0].ID, storage.savedGrants[0].OAuthClientID)
}

// Validation happens before discovery or persistence for incomplete manual
// input.
func TestConfigure_rejectsManualRegistrationWithoutClientID(t *testing.T) {
	// Supply incomplete manual configuration.
	err := NewFlowManager(newFakeStorage(), newFakeFlowStore()).Configure(
		context.Background(),
		testOwner(),
		ClientConfig{
			Issuer:       "https://issuer.example",
			Resource:     "mcp",
			Registration: types.RegistrationTypeManual,
		},
	)

	// Validation must fail before discovery or persistence.
	require.ErrorIs(t, err, errors.ErrOAuthClientIDRequired)
}
