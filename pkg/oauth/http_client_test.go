package oauth

import (
	"context"
	"errors"
	"net/http"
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
