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
	"golang.org/x/oauth2"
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
		Issuer: server.URL,
		Credentials: &ClientCredentials{
			ClientID:     "manual-client",
			ClientSecret: "manual-secret",
		},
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
				"issuer":                 server.URL,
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

// Verifies that dynamic registration can return a client ID without a secret
// and that the resulting public client persists auth method "none".
func TestConfigure_dynamicRegistrationSupportsPublicClient(t *testing.T) {
	// Advertise only public token authentication and return a secret-free
	// dynamic registration.
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			http.NotFound(w, r)
		case "/.well-known/oauth-authorization-server":
			writeOAuthTestJSON(t, w, map[string]any{
				"issuer":                                server.URL,
				"authorization_endpoint":                server.URL + "/authorize",
				"token_endpoint":                        server.URL + "/token",
				"registration_endpoint":                 server.URL + "/register",
				"token_endpoint_auth_methods_supported": []string{"none"},
			})
		case "/register":
			writeOAuthTestJSON(t, w, map[string]string{
				"client_id":                  "dynamic-public-client",
				"token_endpoint_auth_method": "none",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	// Configure the owner through dynamic registration.
	storage := newFakeStorage()
	err := NewFlowManager(storage, newFakeFlowStore()).Configure(
		context.Background(),
		testOwner(),
		ClientConfig{
			Issuer:       server.URL,
			RedirectURL:  "https://endeavor.example/v2/oauth/callback",
			Resource:     "mcp",
			Registration: RegistrationTypeDynamic,
		},
	)

	// The stored client must remain public and contain no secret reference.
	require.NoError(t, err)
	require.Len(t, storage.savedClients, 1)
	require.Equal(t, TokenEndpointAuthMethodNone, storage.savedClients[0].TokenEndpointAuthMethod)
	require.False(t, storage.savedClients[0].ClientSecretRef.Valid)
}

// Ensures dynamic registration discovers the provider, creates a client, and
// saves that client with the owner's grant.
func TestFlowManager_dynamicRegistrationAuthorizationAndRefresh(t *testing.T) {
	// Use the lifecycle provider to record registration, exchange, refresh, and
	// authenticated resource calls.
	server := newOAuthLifecycleServer(t)
	owner := testOwner()
	resource := server.URL + "/resource"
	redirectURL := "https://endeavor.example/oauth/callback"
	storage := newFakeStorage()
	flows := newFakeFlowStore()
	manager := NewFlowManager(storage, flows)

	// Dynamically register the confidential client and verify its callback
	// registration data.
	require.NoError(t, manager.Configure(context.Background(), owner, ClientConfig{
		Issuer:       server.URL,
		RedirectURL:  redirectURL,
		Resource:     resource,
		Scopes:       []string{"resource.read"},
		Registration: RegistrationTypeDynamic,
	}))
	require.Equal(t, 1, server.stats().RegistrationCalls)
	require.Equal(t, []string{redirectURL}, server.stats().RedirectURIs)

	// Begin authorization and verify that the persisted resource is present in
	// the provider URL.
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

	// Complete the callback and confirm exactly one authorization-code exchange
	// produced the owner's durable grant.
	completedOwner, err := manager.CompleteAuthCode(context.Background(), Callback{
		State:  state,
		Code:   "authorization-code",
		Issuer: server.URL,
	})
	require.NoError(t, err)
	require.Equal(t, owner, completedOwner)
	require.Equal(t, 1, server.stats().TokenCalls)

	// Acquire a refresh lease, replace the expired token, and call the protected
	// resource with the authenticated client.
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

// Verifies that supplying a replacement secret rotates confidential client
// material without retaining the previous Coffer entry.
func TestConfigure_manualConfidentialClientRotatesSecret(t *testing.T) {
	// Seed an existing confidential client and its encrypted secret.
	server := newOAuthProviderServer(t)
	defer server.Close()
	owner := testOwner()
	client := testClient(server.URL)
	secretID := ulid.MakeSecure()
	client.ClientSecretRef = ulid.NullULID{ULID: secretID, Valid: true}
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.clientSecrets[secretID] = "old-secret"
	storage.grants[key] = &store.GrantRecord{
		ID:            ulid.MakeSecure(),
		Key:           key,
		OAuthClientID: client.ID,
		GrantType:     GrantTypeAuthorizationCode,
		Scopes:        []string{"mcp"},
	}

	// Reconfigure the same manual client with explicit replacement material.
	err := NewFlowManager(storage, newFakeFlowStore()).Configure(context.Background(), owner, ClientConfig{
		Issuer: server.URL,
		Credentials: &ClientCredentials{
			ClientID:     client.Key.ClientID,
			ClientSecret: "replacement-secret",
		},
		Resource:     key.Resource,
		Scopes:       []string{"mcp"},
		Registration: RegistrationTypeManual,
	})

	// The new reference resolves to the replacement, while the old secret is
	// gone.
	require.NoError(t, err)
	saved := storage.savedClients[len(storage.savedClients)-1]
	require.True(t, saved.ClientSecretRef.Valid)
	require.NotEqual(t, secretID, saved.ClientSecretRef.ULID)
	require.Equal(t, "replacement-secret", storage.clientSecrets[saved.ClientSecretRef.ULID])
	require.NotContains(t, storage.clientSecrets, secretID)
}

// Omitting the credentials object retains an existing manual client's
// identity, authentication method, encrypted secret, and compatible token.
func TestConfigure_omittedManualCredentialsPreserveClientAndToken(t *testing.T) {
	// Seed a configured confidential client and an authorized owner grant.
	server := newOAuthProviderServer(t)
	t.Cleanup(server.Close)
	owner := testOwner()
	client := testClient(server.URL)
	secretID := ulid.MakeSecure()
	tokenID := ulid.MakeSecure()
	client.ClientSecretRef = ulid.NullULID{ULID: secretID, Valid: true}
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.clientSecrets[secretID] = "existing-secret"
	storage.tokens[tokenID] = &oauth2.Token{AccessToken: "existing-token"}
	storage.grants[key] = &store.GrantRecord{
		ID:            ulid.MakeSecure(),
		Key:           key,
		OAuthClientID: client.ID,
		GrantType:     GrantTypeAuthorizationCode,
		Scopes:        []string{"mcp"},
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}

	// Reconfigure non-credential details without supplying a credentials object.
	err := NewFlowManager(storage, newFakeFlowStore()).Configure(context.Background(), owner, ClientConfig{
		Issuer:       server.URL,
		Resource:     key.Resource,
		Scopes:       []string{"mcp"},
		Registration: RegistrationTypeManual,
	})

	// Existing confidential material and authorization remain usable.
	require.NoError(t, err)
	savedClient := storage.savedClients[len(storage.savedClients)-1]
	require.Equal(t, client.Key.ClientID, savedClient.Key.ClientID)
	require.Equal(t, TokenEndpointAuthMethodBasic, savedClient.TokenEndpointAuthMethod)
	require.Equal(t, client.ClientSecretRef, savedClient.ClientSecretRef)
	require.Equal(t, "existing-secret", storage.clientSecrets[secretID])
	savedGrant := storage.savedGrants[len(storage.savedGrants)-1]
	require.Equal(t, ulid.NullULID{ULID: tokenID, Valid: true}, savedGrant.TokenRef)
	require.Equal(t, "existing-token", storage.tokens[tokenID].AccessToken)
}

// Verifies that supplying only a client ID converts a confidential client to a
// public client and invalidates secret and token material.
func TestConfigure_manualPublicClientClearsSecretAndToken(t *testing.T) {
	// Seed a confidential client, secret, and token-bearing owner grant.
	server := newOAuthProviderServer(t)
	defer server.Close()
	owner := testOwner()
	client := testClient(server.URL)
	secretID := ulid.MakeSecure()
	tokenID := ulid.MakeSecure()
	client.ClientSecretRef = ulid.NullULID{ULID: secretID, Valid: true}
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.clientSecrets[secretID] = "old-secret"
	storage.tokens[tokenID] = &oauth2.Token{AccessToken: "stale-token"}
	storage.grants[key] = &store.GrantRecord{
		ID:            ulid.MakeSecure(),
		Key:           key,
		OAuthClientID: client.ID,
		GrantType:     GrantTypeAuthorizationCode,
		Scopes:        []string{"mcp"},
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}

	// Reconfigure with the same client ID and no secret.
	err := NewFlowManager(storage, newFakeFlowStore()).Configure(context.Background(), owner, ClientConfig{
		Issuer: server.URL,
		Credentials: &ClientCredentials{
			ClientID: client.Key.ClientID,
		},
		Resource:     key.Resource,
		Scopes:       []string{"mcp"},
		Registration: RegistrationTypeManual,
	})

	// Public auth method "none" must persist with neither the previous secret
	// nor the incompatible access token.
	require.NoError(t, err)
	savedClient := storage.savedClients[len(storage.savedClients)-1]
	require.Equal(t, TokenEndpointAuthMethodNone, savedClient.TokenEndpointAuthMethod)
	require.False(t, savedClient.ClientSecretRef.Valid)
	require.NotContains(t, storage.clientSecrets, secretID)
	savedGrant := storage.savedGrants[len(storage.savedGrants)-1]
	require.False(t, savedGrant.TokenRef.Valid)
	require.NotContains(t, storage.tokens, tokenID)
}
