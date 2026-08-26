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

// Beginning a flow fails before creating state when its grant, client, or
// provider is not usable.
func TestBeginAuthCode_requiresConfiguredDependencies(t *testing.T) {
	t.Run("missing grant", func(t *testing.T) {
		_, err := NewFlowManager(newFakeStorage(), newFakeFlowStore()).BeginAuthCode(
			context.Background(), testOwner(), AuthorizationOptions{Resource: "mcp"},
		)
		// No grant means there is no owner/resource authorization to begin.
		require.ErrorIs(t, err, errors.ErrNotFound)
	})

	t.Run("missing client", func(t *testing.T) {
		owner := testOwner()
		storage := newFakeStorage()
		key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
		storage.grants[key] = &store.GrantRecord{OAuthClientID: ulid.MakeSecure(), Key: key}
		_, err := NewFlowManager(storage, newFakeFlowStore()).BeginAuthCode(
			context.Background(), owner, AuthorizationOptions{Resource: "mcp"},
		)
		// A grant pointing at a missing client cannot produce an authorization URL.
		require.ErrorIs(t, err, errors.ErrNotFound)
	})

	t.Run("missing persisted endpoints", func(t *testing.T) {
		owner := testOwner()
		client := testClient("https://issuer.example")
		client.AuthorizationEndpoint = ""
		storage := newFakeStorage()
		storage.clients[client.ID] = &client
		key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"}
		storage.grants[key] = &store.GrantRecord{OAuthClientID: client.ID, Key: key}
		flows := newFakeFlowStore()
		_, err := NewFlowManager(storage, flows).BeginAuthCode(
			context.Background(), owner, AuthorizationOptions{Resource: "mcp"},
		)
		// Invalid persisted configuration fails before creating browser state.
		require.ErrorIs(t, err, errors.ErrOAuthConfig)
		require.Empty(t, flows.flows)
	})
}

// Deauthorization clears the token but retains the grant configuration needed
// to begin a replacement authorization flow.
func TestDeauthorizeRetainsGrantConfiguration(t *testing.T) {
	owner := testOwner()
	storage := newFakeStorage()
	key := store.GrantKey{
		OwnerKind: owner.Kind,
		OwnerID:   owner.ID,
		Resource:  "mcp",
	}
	tokenID := ulid.MakeSecure()
	storage.grants[key] = &store.GrantRecord{
		ID:            ulid.MakeSecure(),
		Key:           key,
		OAuthClientID: ulid.MakeSecure(),
		TokenRef:      ulid.NullULID{ULID: tokenID, Valid: true},
		TokenExpiry:   time.Now().Add(time.Hour),
	}
	storage.tokens[tokenID] = &oauth2.Token{AccessToken: "access-token"}

	err := NewFlowManager(storage, newFakeFlowStore()).Deauthorize(context.Background(), owner)

	require.NoError(t, err)
	grant, ok := storage.grants[key]
	require.True(t, ok)
	require.False(t, grant.TokenRef.Valid)
	require.True(t, grant.TokenExpiry.IsZero())
	_, ok = storage.tokens[tokenID]
	require.False(t, ok)
}

// Beginning an authorization flow returns a usable URL and persists the state,
// PKCE verifier reference, owner, and expiry needed by the callback.
func TestBeginAuthCode_persistsPKCEFlowAndReturnsURL(t *testing.T) {
	start := time.Now()

	// Set up a provider and the persisted client/grant relationship that
	// BeginAuthCode resolves before creating the browser flow.
	server := newOAuthProviderServer(t)
	defer server.Close()

	owner := testOwner()
	client := testClient(server.URL)
	grant := store.GrantRecord{
		ID:            ulid.MakeSecure(),
		Key:           store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"},
		OAuthClientID: client.ID,
		GrantType:     types.GrantTypeAuthorizationCode,
		Scopes:        []string{"openid"},
	}
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[grant.Key] = &grant
	flows := newFakeFlowStore()

	// Begin the flow and inspect the public authorization request.
	result, err := NewFlowManager(storage, flows).BeginAuthCode(context.Background(), owner, AuthorizationOptions{
		Resource:    "mcp",
		RedirectURL: "https://endeavor.example/oauth/callback",
		Scopes:      []string{"attacker.requested"},
	})
	// The operation succeeds and returns a public flow identifier.
	require.NoError(t, err)
	require.NotEmpty(t, result.FlowID)

	// The URL must contain the client, resource, state, and S256 PKCE challenge
	// required for a secure authorization-code request.
	parsed, err := url.Parse(result.URL)
	require.NoError(t, err)
	require.Equal(t, "http", parsed.Scheme)
	require.Equal(t, "client", parsed.Query().Get("client_id"))
	require.Equal(t, "S256", parsed.Query().Get("code_challenge_method"))
	require.NotEmpty(t, parsed.Query().Get("state"))
	require.NotEmpty(t, parsed.Query().Get("code_challenge"))
	require.Equal(t, "mcp", parsed.Query().Get("resource"))
	require.Equal(t, "openid", parsed.Query().Get("scope"))
	require.NotContains(t, parsed.Query().Get("scope"), "attacker.requested")

	// Inspect the durable record separately from the returned URL. This checks
	// that the callback can be recovered by another Endeavor node.
	id, err := ulid.Parse(result.FlowID)
	require.NoError(t, err)
	flow := flows.flows[id]
	// The durable record must be awaiting, owner-scoped, and linked to verifier
	// material that can be loaded by the callback handler.
	require.Equal(t, types.FlowAwaiting, flow.Status)
	require.Equal(t, grant.Key, flow.Owner)
	require.True(t, flow.CodeVerifierSecretRef.Valid)
	require.NotEmpty(t, flow.CodeVerifier)
	require.Empty(t, flow.AuthorizationURL)
	// The flow receives the expected ten-minute lifetime, with a small tolerance
	// for the time spent constructing the request.
	require.WithinDuration(t, time.Now().Add(10*time.Minute), flow.ExpiresAt, time.Since(start))
}

// The successful callback sequence is claim, exchange, token persistence,
// verifier cleanup, and terminal flow completion.
func TestCompleteAuthCode_persistsTokenAndFinishesFlow(t *testing.T) {
	// Seed a claimed-flow candidate and the verifier that would normally come
	// from Coffer.
	server := newOAuthProviderServer(t)
	defer server.Close()

	owner := testOwner()
	client := testClient(server.URL)
	flowID := ulid.MakeSecure()
	secretID := ulid.MakeSecure()
	state := "callback-state"
	flow := store.FlowRecord{
		ID:                    flowID,
		Owner:                 store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"},
		OAuthClientID:         client.ID,
		FlowKind:              types.FlowKindCode,
		GrantType:             types.GrantTypeAuthorizationCode,
		StateHash:             hashState(state),
		CodeVerifierSecretRef: ulid.NullULID{ULID: secretID, Valid: true},
		RedirectURL:           "https://endeavor.example/oauth/callback",
		Status:                types.FlowAwaiting,
		ExpiresAt:             time.Now().Add(10 * time.Minute),
	}

	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[flow.Owner] = &store.GrantRecord{
		Key:           flow.Owner,
		OAuthClientID: client.ID,
		GrantType:     types.GrantTypeAuthorizationCode,
	}
	flows := newFakeFlowStore()
	flows.flows[flowID] = &flow
	flows.byState[string(flow.StateHash)] = flowID
	flows.verifiers[secretID] = oauth2.GenerateVerifier()

	// Complete the callback against the test token endpoint.
	result, err := NewFlowManager(storage, flows).CompleteAuthCode(context.Background(), Callback{
		State:  state,
		Code:   "authorization-code",
		Issuer: server.URL,
	})
	// Completion returns the original owner only after the token is persisted.
	require.NoError(t, err)
	require.Equal(t, owner, result)
	// Exactly one replacement token is persisted and the flow finishes
	// successfully after its verifier is cleaned up.
	require.Len(t, storage.savedGrantTokens, 1)
	require.Equal(t, "access-token", storage.savedGrantTokens[0].AccessToken)
	require.Len(t, flows.finished, 1)
	require.Equal(t, types.FlowSucceeded, flows.finished[0].status)
	require.Equal(t, []ulid.ULID{secretID}, flows.deleted)
}

// A provider denial is terminal and never reaches client discovery or token
// exchange.
func TestCompleteAuthCode_denialFinishesFailedAndCleansVerifier(t *testing.T) {
	owner := testOwner()
	client := testClient("https://issuer.example")
	flowID := ulid.MakeSecure()
	secretID := ulid.MakeSecure()
	state := "denied-state"
	flow := store.FlowRecord{
		ID:                    flowID,
		Owner:                 store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"},
		OAuthClientID:         client.ID,
		StateHash:             hashState(state),
		CodeVerifierSecretRef: ulid.NullULID{ULID: secretID, Valid: true},
		Status:                types.FlowAwaiting,
	}
	flows := newFakeFlowStore()
	flows.flows[flowID] = &flow
	flows.byState[string(flow.StateHash)] = flowID
	flows.verifiers[secretID] = "verifier"

	// The denial should still finish the claimed flow and clean its verifier.
	_, err := NewFlowManager(newFakeStorage(), flows).CompleteAuthCode(context.Background(), Callback{
		State: state,
		Error: "access_denied",
	})
	// The provider error is exposed as the typed denial error.
	require.Error(t, err)
	require.ErrorIs(t, err, errors.ErrOAuthAuthorizationDenied)
	// Denial still closes the flow and removes its one-time verifier.
	require.Len(t, flows.finished, 1)
	require.Equal(t, types.FlowFailed, flows.finished[0].status)
	require.Equal(t, []ulid.ULID{secretID}, flows.deleted)
}

// The callback issuer is checked after claiming but before exchanging the
// authorization code.
func TestCompleteAuthCode_rejectsIssuerMismatch(t *testing.T) {
	server := newOAuthProviderServer(t)
	defer server.Close()
	storage, flows, _, state, secretID := completionFixture(server.URL)

	result, err := NewFlowManager(storage, flows).CompleteAuthCode(context.Background(), Callback{
		State:  state,
		Code:   "authorization-code",
		Issuer: "https://different-issuer.example",
	})
	// The callback cannot complete when its issuer differs from the registered
	// provider, and no token exchange or persistence should occur.
	require.ErrorIs(t, err, errors.ErrOAuthCallbackIssuerMismatch)
	require.Empty(t, storage.savedGrantTokens)
	require.Equal(t, types.FlowFailed, flows.finished[0].status)
	require.Equal(t, []ulid.ULID{secretID}, flows.deleted)
	require.Equal(t, Owner{}, result)
}

// A provider token endpoint failure is surfaced and does not persist a token.
func TestCompleteAuthCode_exchangeFailureFinishesFailed(t *testing.T) {
	server := newOAuthProviderServerWithTokenStatus(t, http.StatusBadGateway)
	defer server.Close()
	storage, flows, _, state, secretID := completionFixture(server.URL)

	_, err := NewFlowManager(storage, flows).CompleteAuthCode(context.Background(), Callback{
		State: state,
		Code:  "authorization-code",
	})
	// Provider exchange failure becomes the typed code-exchange error and leaves
	// no persisted token behind.
	require.ErrorIs(t, err, errors.ErrOAuthCodeExchange)
	require.Empty(t, storage.savedGrantTokens)
	require.Equal(t, types.FlowFailed, flows.finished[0].status)
	require.Equal(t, []ulid.ULID{secretID}, flows.deleted)
}

// The public read and cancellation paths use the owner's flow scope and return
// only safe durable state.
func TestCancelAndStatus_areOwnerScoped(t *testing.T) {
	owner := testOwner()
	flowID := ulid.MakeSecure()
	flow := store.FlowRecord{
		ID:        flowID,
		Owner:     store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"},
		Status:    types.FlowAwaiting,
		Error:     "authorization_failed",
		ExpiresAt: time.Now().Add(time.Minute),
	}
	flows := newFakeFlowStore()
	flows.flows[flowID] = &flow
	flows.verifiers[ulid.MakeSecure()] = "unused"
	manager := NewFlowManager(newFakeStorage(), flows)

	// A different owner must not be able to inspect or cancel this flow.
	wrongOwner := testOwner()
	_, err := manager.Status(context.Background(), wrongOwner, flowID.String())
	// Both reads and cancellation must reject an owner that does not own the flow.
	require.Error(t, err)
	require.Error(t, manager.Cancel(context.Background(), wrongOwner, flowID.String()))
	require.Empty(t, flows.canceled)

	// Status reads the durable record without changing its state.
	status, err := manager.Status(context.Background(), owner, flowID.String())
	// The correct owner can read the flow without exposing provider data.
	require.NoError(t, err)
	require.Equal(t, types.FlowAwaiting, status.Status)
	require.Equal(t, "authorization_failed", status.ErrorCode)
	require.Equal(t, flow.ExpiresAt, status.ExpiresAt)

	flow.ExpiresAt = time.Now().Add(-time.Minute)
	expired, err := manager.Status(context.Background(), owner, flowID.String())
	require.NoError(t, err)
	require.Equal(t, types.FlowFailed, expired.Status)
	require.Equal(t, "authorization_expired", expired.ErrorCode)

	// Cancel performs the owner-scoped transition.
	require.NoError(t, manager.Cancel(context.Background(), owner, flowID.String()))
	// The cancellation is recorded against the exact flow ID.
	require.Equal(t, []ulid.ULID{flowID}, flows.canceled)
}

// testOwner returns a valid integration owner for manager tests.
func testOwner() Owner {
	return Owner{Kind: OwnerKindIntegration, ID: ulid.MakeSecure()}
}

// testClient returns a manual client record whose endpoints can be overridden
// by an httptest provider.
func testClient(issuer string) store.ClientRecord {
	return store.ClientRecord{
		ID: ulid.MakeSecure(),
		Key: store.ClientKey{
			Issuer:       issuer,
			ClientID:     "client",
			Registration: types.RegistrationTypeManual,
		},
		AuthorizationEndpoint:   issuer + "/authorize",
		TokenEndpoint:           issuer + "/token",
		TokenEndpointAuthMethod: types.TokenEndpointAuthMethodBasic,
		Scopes:                  []string{"openid"},
	}
}

// completionFixture creates the durable flow, client, grant, and verifier
// needed by callback failure tests.
func completionFixture(issuer string) (*fakeStorage, *fakeFlowStore, Owner, string, ulid.ULID) {
	owner := testOwner()
	client := testClient(issuer)
	flowID := ulid.MakeSecure()
	secretID := ulid.MakeSecure()
	state := "completion-test-state"
	flow := store.FlowRecord{
		ID:                    flowID,
		Owner:                 store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "mcp"},
		OAuthClientID:         client.ID,
		FlowKind:              types.FlowKindCode,
		GrantType:             types.GrantTypeAuthorizationCode,
		StateHash:             hashState(state),
		CodeVerifierSecretRef: ulid.NullULID{ULID: secretID, Valid: true},
		RedirectURL:           "https://endeavor.example/oauth/callback",
		Status:                types.FlowAwaiting,
		ExpiresAt:             time.Now().Add(10 * time.Minute),
	}
	storage := newFakeStorage()
	storage.clients[client.ID] = &client
	storage.grants[flow.Owner] = &store.GrantRecord{
		Key:           flow.Owner,
		OAuthClientID: client.ID,
		GrantType:     types.GrantTypeAuthorizationCode,
	}
	flows := newFakeFlowStore()
	flows.flows[flowID] = &flow
	flows.byState[string(flow.StateHash)] = flowID
	flows.verifiers[secretID] = oauth2.GenerateVerifier()
	return storage, flows, owner, state, secretID
}

// newOAuthProviderServer serves the minimum provider surface needed by the
// OAuth tests: generic discovery, authorization-code exchange, refresh, and a
// protected resource endpoint.
func newOAuthProviderServer(t *testing.T) *httptest.Server {
	return newOAuthProviderServerWithTokenStatus(t, http.StatusOK)
}

// newOAuthProviderServerWithTokenStatus creates the shared provider fixture
// with a configurable token endpoint response for refresh/exchange failures.
func newOAuthProviderServerWithTokenStatus(t *testing.T, tokenStatus int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			http.NotFound(w, r)
		case "/.well-known/oauth-authorization-server":
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"issuer":                 "http://" + r.Host,
				"authorization_endpoint": "http://" + r.Host + "/authorize",
				"token_endpoint":         "http://" + r.Host + "/token",
			}))
		case "/token":
			require.NoError(t, r.ParseForm())
			if r.Form.Get("grant_type") == "authorization_code" {
				require.Equal(t, "authorization-code", r.Form.Get("code"))
			}
			if tokenStatus != http.StatusOK {
				http.Error(w, "token endpoint failure", tokenStatus)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"access_token":  "access-token",
				"refresh_token": "refresh-token",
				"token_type":    "Bearer",
				"expires_in":    3600,
			}))
		case "/resource":
			require.Equal(t, "Bearer access-token", r.Header.Get("Authorization"))
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
}

// Verifies OAuth configuration lookup and resource retrieval.
func TestFlowManagerConfiguredUsesPersistedClientAndGrant(t *testing.T) {
	owner := testOwner()
	client := testClient("https://issuer.example")
	storage := newFakeStorage()
	manager := NewFlowManager(storage, newFakeFlowStore())

	configured, err := manager.Configured(context.Background(), owner)
	require.NoError(t, err)
	require.False(t, configured)

	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: "https://canonical.example/resource"}
	storage.clients[client.ID] = &client
	storage.grants[key] = &store.GrantRecord{Key: key, OAuthClientID: client.ID}

	configured, err = manager.Configured(context.Background(), owner)
	require.NoError(t, err)
	require.True(t, configured)

	resource, err := manager.GrantResource(context.Background(), owner)
	require.NoError(t, err)
	require.Equal(t, key.Resource, resource)
}
