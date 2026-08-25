package oauth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	oautherrors "go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

// The normal fast path returns a valid token immediately without taking a
// distributed lease.
func TestHTTPClient_usesValidTokenWithoutRefresh(t *testing.T) {
	// Arrange a valid access token and no refresh lease.
	server := newOAuthProviderServer(t)
	defer server.Close()

	owner := testOwner()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		AccessToken: "access-token",
		Expiry:      time.Now().Add(time.Hour),
	}

	// A valid token should return through the fast path.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, "mcp",
	)

	// No lease or token write should be involved.
	require.NoError(t, err)
	require.Equal(t, 0, storage.refreshClaims)
	require.Empty(t, storage.savedGrantTokens)
	require.NotNil(t, httpClient)
}

// The distributed refresh path persists a replacement token, and the returned
// client sends that token to the protected resource.
func TestHTTPClient_refreshesExpiredTokenAndPersistsReplacement(t *testing.T) {
	// Seed an expired token and a lease that this node is allowed to claim.
	server := newOAuthProviderServer(t)
	defer server.Close()

	owner := testOwner()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	leaseID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		AccessToken:  "expired-access-token",
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(-time.Minute),
	}
	storage.refreshLease = &store.RefreshLease{ID: leaseID, ExpiresAt: time.Now().Add(time.Minute)}

	// An expired token should claim the lease, refresh, and persist the
	// replacement before returning.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, "mcp",
	)

	// Confirm the replacement token and matching lease cleanup were recorded.
	require.NoError(t, err)
	require.Len(t, storage.savedGrantTokens, 1)
	require.Equal(t, "access-token", storage.savedGrantTokens[0].AccessToken)
	require.Equal(t, []ulid.ULID{leaseID}, storage.releases)
	require.NotNil(t, httpClient)

	// Exercise the returned transport to prove it uses the replacement token.
	req, err := http.NewRequest(http.MethodGet, server.URL+"/resource", nil)
	require.NoError(t, err)
	resp, err := httpClient.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

// A node which does not acquire the refresh lease performs no token refresh or
// persistence.
func TestHTTPClient_returnsRefreshInProgressWithoutRefreshing(t *testing.T) {
	// Arrange an expired token while withholding the refresh lease.
	owner := testOwner()
	server := newOAuthProviderServer(t)
	defer server.Close()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(-time.Minute),
	}
	// A nil lease means another node already owns the refresh lease.
	storage.refreshLease = nil

	// The manager should stop at lease contention.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, "mcp",
	)

	// No refresh, token write, or release is allowed without ownership.
	require.ErrorIs(t, err, oautherrors.ErrOAuthRefreshInProgress)
	require.Nil(t, httpClient)
	require.Empty(t, storage.savedGrantTokens)
	require.Empty(t, storage.releases)
}

// Verifies that a waiter reloads durable state after winning the refresh lease
// and reuses a valid token written by another node instead of refreshing again.
func TestHTTPClient_reloadsTokenAfterClaimingLease(t *testing.T) {
	// Seed an expired token and simulate another node replacing it immediately
	// after this caller acquires the lease.
	owner := testOwner()
	server := newOAuthProviderServer(t)
	defer server.Close()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	leaseID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		RefreshToken: "stale-refresh-token",
		Expiry:       time.Now().Add(-time.Minute),
	}
	storage.refreshLease = &store.RefreshLease{ID: leaseID}
	storage.onClaimRefresh = func() {
		storage.mu.Lock()
		defer storage.mu.Unlock()
		storage.tokens[tokenID] = &oauth2.Token{
			AccessToken: "winner-token",
			Expiry:      time.Now().Add(time.Hour),
		}
	}

	// Requesting a client exercises the post-lease reload path.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, key.Resource,
	)

	// The winning token is returned without another provider exchange or token
	// write, and this caller still releases its lease.
	require.NoError(t, err)
	require.NotNil(t, httpClient)
	require.Empty(t, storage.savedGrantTokens)
	require.Equal(t, []ulid.ULID{leaseID}, storage.releases)
}

// Lease cleanup still runs when the provider rejects the refresh request.
func TestHTTPClient_refreshFailureStillReleasesLease(t *testing.T) {
	// Arrange an expired token, an owned lease, and a failing token endpoint.
	server := newOAuthProviderServerWithTokenStatus(t, http.StatusBadGateway)
	defer server.Close()

	owner := testOwner()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	leaseID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(-time.Minute),
	}
	storage.refreshLease = &store.RefreshLease{ID: leaseID}

	// Refresh should fail after the lease is acquired.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, "mcp",
	)

	// The failure must not persist a token, but the owned lease must be released.
	require.Error(t, err)
	require.Nil(t, httpClient)
	require.Empty(t, storage.savedGrantTokens)
	require.Equal(t, []ulid.ULID{leaseID}, storage.releases)
}

// A lease-claim failure stops before token refresh and does not attempt a
// release for an unowned lease.
func TestHTTPClient_leaseErrorsStopRefresh(t *testing.T) {
	// Arrange an expired token and a storage failure during lease acquisition.
	server := newOAuthProviderServer(t)
	defer server.Close()

	owner := testOwner()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(-time.Minute),
	}
	leaseErr := errors.New("lease database unavailable")
	storage.claimRefreshErr = leaseErr

	// The manager should return the storage error before contacting the token
	// endpoint.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, "mcp",
	)

	// No token write or release is possible without an acquired lease.
	require.ErrorIs(t, err, leaseErr)
	require.Nil(t, httpClient)
	require.Empty(t, storage.savedGrantTokens)
	require.Empty(t, storage.releases)
}

// A refreshed token is never returned when durable persistence fails, and the
// lease is still released.
func TestHTTPClient_tokenPersistenceFailureStillReleasesLease(t *testing.T) {
	// Arrange a refresh that succeeds at the provider but fails during storage.
	server := newOAuthProviderServer(t)
	defer server.Close()

	owner := testOwner()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	leaseID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		RefreshToken: "refresh-token",
		Expiry:       time.Now().Add(-time.Minute),
	}
	storage.refreshLease = &store.RefreshLease{ID: leaseID}
	tokenSaveErr := errors.New("token database unavailable")
	storage.saveTokenErr = tokenSaveErr

	// The manager must report persistence failure rather than return a client.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, "mcp",
	)

	// The lease still belongs to this attempt and must be released.
	require.ErrorIs(t, err, tokenSaveErr)
	require.Nil(t, httpClient)
	require.Equal(t, []ulid.ULID{leaseID}, storage.releases)
}

// Verifies that a provider invalid_grant response removes only the unusable
// token, releases the lease, and reports that authorization is required.
func TestHTTPClient_invalidGrantClearsTokenAndRequiresAuthorization(t *testing.T) {
	// Serve a standards-shaped invalid_grant response and seed the expired
	// refresh token that will trigger it.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"invalid_grant"}`))
	}))
	t.Cleanup(server.Close)

	owner := testOwner()
	client := testClient(server.URL)
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
	tokenID := ulid.MakeSecure()
	leaseID := ulid.MakeSecure()
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
	}
	storage.tokens[tokenID] = &oauth2.Token{
		RefreshToken: "invalid-refresh-token",
		Expiry:       time.Now().Add(-time.Minute),
	}
	storage.refreshLease = &store.RefreshLease{ID: leaseID}

	// Attempt the coordinated refresh.
	httpClient, err := NewFlowManager(storage, newFakeFlowStore()).HTTPClient(
		context.Background(), owner, key.Resource,
	)

	// The client is not returned, durable token state is cleared, and the owned
	// lease is released for future authorization.
	require.ErrorIs(t, err, oautherrors.ErrOAuthTokenRequired)
	require.Nil(t, httpClient)
	require.False(t, storage.grants[key].TokenRef.Valid)
	require.NotContains(t, storage.tokens, tokenID)
	require.Equal(t, []ulid.ULID{leaseID}, storage.releases)
}

// Verifies that a manual public client completes PKCE exchange and coordinated
// refresh without sending Basic authentication or a client_secret parameter.
func TestHTTPClient_publicClientExchangeAndRefreshSendNoSecret(t *testing.T) {
	// Serve public-client metadata, inspect both token requests, and issue an
	// expired exchange token followed by a usable refresh token.
	var (
		mu         sync.Mutex
		tokenCalls int
		server     *httptest.Server
	)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			http.NotFound(w, r)
		case "/.well-known/oauth-authorization-server":
			writeOAuthTestJSON(t, w, map[string]any{
				"issuer":                                server.URL,
				"authorization_endpoint":                server.URL + "/authorize",
				"token_endpoint":                        server.URL + "/token",
				"grant_types_supported":                 []string{"authorization_code"},
				"token_endpoint_auth_methods_supported": []string{"none"},
			})
		case "/token":
			// Both authorization-code exchange and refresh must identify only
			// the public client.
			require.NoError(t, r.ParseForm())
			_, _, basic := r.BasicAuth()
			require.False(t, basic)
			require.Equal(t, "public-client", r.Form.Get("client_id"))
			require.Empty(t, r.Form.Get("client_secret"))

			mu.Lock()
			tokenCalls++
			call := tokenCalls
			mu.Unlock()
			if call == 1 {
				require.Equal(t, "authorization_code", r.Form.Get("grant_type"))
				require.NotEmpty(t, r.Form.Get("code_verifier"))
				writeOAuthTestJSON(t, w, map[string]any{
					"access_token":  "expired-token",
					"refresh_token": "refresh-token",
					"token_type":    "Bearer",
					"expires_in":    -1,
				})
			} else {
				require.Equal(t, "refresh_token", r.Form.Get("grant_type"))
				writeOAuthTestJSON(t, w, map[string]any{
					"access_token":  "fresh-token",
					"refresh_token": "refresh-token",
					"token_type":    "Bearer",
					"expires_in":    3600,
				})
			}
		case "/resource":
			require.Equal(t, "Bearer fresh-token", r.Header.Get("Authorization"))
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	// Persist a client ID without a secret so configuration selects token
	// endpoint authentication method "none".
	owner := testOwner()
	resource := server.URL + "/resource"
	storage := newFakeStorage()
	flows := newFakeFlowStore()
	manager := NewFlowManager(storage, flows)
	require.NoError(t, manager.Configure(context.Background(), owner, ClientConfig{
		Issuer: server.URL,
		Credentials: &ClientCredentials{
			ClientID: "public-client",
		},
		RedirectURL:  "https://endeavor.example/v2/oauth/callback",
		Resource:     resource,
		Scopes:       []string{"resource.read"},
		Registration: RegistrationTypeManual,
	}))

	// Begin and complete the browser flow, proving S256 PKCE is still required
	// for the public client.
	authorization, err := manager.BeginAuthCode(context.Background(), owner, AuthorizationOptions{
		Resource:    resource,
		RedirectURL: "https://endeavor.example/v2/oauth/callback",
	})
	require.NoError(t, err)
	authorizationURL, err := url.Parse(authorization.URL)
	require.NoError(t, err)
	require.Equal(t, "S256", authorizationURL.Query().Get("code_challenge_method"))

	completed, err := manager.CompleteAuthCode(context.Background(), Callback{
		State:  authorizationURL.Query().Get("state"),
		Code:   "authorization-code",
		Issuer: server.URL,
	})
	require.NoError(t, err)
	require.Equal(t, owner, completed)

	// Refresh the deliberately expired token under a lease, then use the
	// returned static-token client against the protected resource.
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

	// Exactly one exchange and one refresh reached the provider.
	mu.Lock()
	require.Equal(t, 2, tokenCalls)
	mu.Unlock()
}
