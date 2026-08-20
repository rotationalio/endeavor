package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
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

// Ensures dynamic registration discovers the provider, creates a client, and
// saves that client with the owner's grant.
func TestFlowManager_dynamicRegistrationAuthorizationAndRefresh(t *testing.T) {
	server := newOAuthLifecycleServer(t)
	owner := testOwner()
	resource := server.URL + "/resource"
	redirectURL := "https://endeavor.example/oauth/callback"
	storage := newFakeStorage()
	flows := newFakeFlowStore()
	manager := NewFlowManager(storage, flows)

	require.NoError(t, manager.Configure(context.Background(), owner, ClientConfig{
		Issuer:       server.URL,
		RedirectURL:  redirectURL,
		Resource:     resource,
		Scopes:       []string{"resource.read"},
		Registration: RegistrationTypeDynamic,
	}))
	require.Equal(t, 1, server.stats().RegistrationCalls)
	require.Equal(t, []string{redirectURL}, server.stats().RedirectURIs)

	authorization, err := manager.BeginAuthCode(context.Background(), owner, AuthorizationOptions{
		Resource:    resource,
		RedirectURL: redirectURL,
	})
	require.NoError(t, err)
	authorizationURL, err := url.Parse(authorization.URL)
	require.NoError(t, err)
	state := authorizationURL.Query().Get("state")
	require.NotEmpty(t, state)
	require.Equal(t, resource, authorizationURL.Query().Get("resource"))

	completedOwner, err := manager.CompleteAuthCode(context.Background(), Callback{
		State:  state,
		Code:   "authorization-code",
		Issuer: server.URL,
	})
	require.NoError(t, err)
	require.Equal(t, owner, completedOwner)
	require.Equal(t, 1, server.stats().TokenCalls)

	storage.refreshLease = &store.RefreshLease{
		ID:        ulid.MakeSecure(),
		ExpiresAt: time.Now().Add(time.Minute),
	}
	client, err := manager.HTTPClient(context.Background(), owner, resource)
	require.NoError(t, err)
	response, err := client.Get(resource)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusNoContent, response.StatusCode)
	require.Equal(t, 2, server.stats().TokenCalls)
	require.Equal(t, 1, storage.refreshClaims)
	require.Len(t, storage.releases, 1)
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
