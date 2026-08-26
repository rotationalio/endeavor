package oauth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	oauthhttp "go.rtnl.ai/endeavor/pkg/oauth/http"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

//=============================================================================
// OAuth Test Server
//=============================================================================

// Serves discovery, registration, token, and protected-resource endpoints for
// complete OAuth manager tests.
type oauthLifecycleServer struct {
	*httptest.Server
	mu                sync.Mutex
	registrationCalls int
	tokenCalls        int
	redirectURIs      []string
}

type oauthLifecycleStats struct {
	RegistrationCalls int
	TokenCalls        int
	RedirectURIs      []string
}

func newOAuthLifecycleServer(t *testing.T) *oauthLifecycleServer {
	t.Helper()
	server := &oauthLifecycleServer{}
	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			http.NotFound(w, r)
		case "/.well-known/oauth-authorization-server":
			writeOAuthTestJSON(t, w, map[string]any{
				"issuer":                                server.URL,
				"authorization_endpoint":                server.URL + "/authorize",
				"token_endpoint":                        server.URL + "/token",
				"registration_endpoint":                 server.URL + "/register",
				"grant_types_supported":                 []string{"authorization_code"},
				"token_endpoint_auth_methods_supported": []string{"client_secret_basic"},
			})
		case "/register":
			var request struct {
				RedirectURIs []string `json:"redirect_uris"`
			}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
			server.mu.Lock()
			server.registrationCalls++
			server.redirectURIs = append([]string(nil), request.RedirectURIs...)
			server.mu.Unlock()
			writeOAuthTestJSON(t, w, map[string]string{
				"client_id":                  "dynamic-client",
				"client_secret":              "dynamic-secret",
				"token_endpoint_auth_method": "client_secret_basic",
			})
		case "/token":
			require.NoError(t, r.ParseForm())
			clientID, clientSecret, ok := r.BasicAuth()
			require.True(t, ok)
			require.Equal(t, "dynamic-client", clientID)
			require.Equal(t, "dynamic-secret", clientSecret)
			server.mu.Lock()
			server.tokenCalls++
			tokenCall := server.tokenCalls
			server.mu.Unlock()
			switch r.Form.Get("grant_type") {
			case "authorization_code":
				require.Equal(t, 1, tokenCall)
				require.Equal(t, "authorization-code", r.Form.Get("code"))
				require.NotEmpty(t, r.Form.Get("code_verifier"))
				writeOAuthTestJSON(t, w, map[string]any{
					"access_token":  "expired-access-token",
					"refresh_token": "refresh-token",
					"token_type":    "Bearer",
					"expires_in":    -1,
				})
			case "refresh_token":
				require.Equal(t, 2, tokenCall)
				require.Equal(t, "refresh-token", r.Form.Get("refresh_token"))
				writeOAuthTestJSON(t, w, map[string]any{
					"access_token":  "access-token",
					"refresh_token": "refresh-token",
					"token_type":    "Bearer",
					"expires_in":    3600,
				})
			default:
				http.Error(w, "unsupported grant", http.StatusBadRequest)
			}
		case "/resource":
			require.Equal(t, "Bearer access-token", r.Header.Get("Authorization"))
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func (s *oauthLifecycleServer) stats() oauthLifecycleStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return oauthLifecycleStats{
		RegistrationCalls: s.registrationCalls,
		TokenCalls:        s.tokenCalls,
		RedirectURIs:      append([]string(nil), s.redirectURIs...),
	}
}

func writeOAuthTestJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	require.NoError(t, json.NewEncoder(w).Encode(value))
}

// Constructs a bounded client that permits local HTTP provider fixtures.
func testOAuthClient() *http.Client {
	return testOAuthPolicy().ProtocolClient()
}

// Constructs the outbound policy shared by local HTTP provider fixtures.
func testOAuthPolicy() oauthhttp.Policy {
	return oauthhttp.New("http://localhost")
}

//=============================================================================
// OAuth Storage Fake
//=============================================================================

// Provides an in-memory implementation of the OAuth storage boundary.
type fakeStorage struct {
	mu sync.Mutex

	clients       map[ulid.ULID]*store.ClientRecord
	grants        map[store.GrantKey]*store.GrantRecord
	tokens        map[ulid.ULID]*oauth2.Token
	clientSecrets map[ulid.ULID]string

	savedClients      []store.ClientRecord
	savedGrants       []store.GrantRecord
	savedGrantTokens  []*oauth2.Token
	deletedClientKeys []store.ClientKey
	refreshLease      *store.RefreshLease
	refreshClaims     int
	releases          []ulid.ULID

	loadGrantErr      error
	loadClientErr     error
	saveClientErr     error
	saveGrantErr      error
	saveTokenErr      error
	claimRefreshErr   error
	releaseRefreshErr error
	onClaimRefresh    func()
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{
		clients:       make(map[ulid.ULID]*store.ClientRecord),
		grants:        make(map[store.GrantKey]*store.GrantRecord),
		tokens:        make(map[ulid.ULID]*oauth2.Token),
		clientSecrets: make(map[ulid.ULID]string),
	}
}

//=============================================================================
// Client Registrations
//=============================================================================

// Dynamic registration reuse accepts an empty client ID; manual lookup still
// supports exact client keys.
func (f *fakeStorage) LoadClient(_ context.Context, key store.ClientKey) (*store.ClientRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loadClientErr != nil {
		return nil, f.loadClientErr
	}
	for _, client := range f.clients {
		if client.Key == key || (client.Key.Issuer == key.Issuer &&
			client.Key.Registration == key.Registration &&
			(key.ClientID == "" || client.Key.ClientID == key.ClientID)) {
			copy := *client
			return &copy, nil
		}
	}
	return nil, errors.ErrNotFound
}

func (f *fakeStorage) LoadClientByID(_ context.Context, id ulid.ULID) (*store.ClientRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loadClientErr != nil {
		return nil, f.loadClientErr
	}
	client, ok := f.clients[id]
	if !ok {
		return nil, errors.ErrNotFound
	}
	copy := *client
	return &copy, nil
}

// Applies client and grant replacement semantics to the in-memory fake so
// manager tests can inspect token and secret invalidation.
func (f *fakeStorage) SaveClientGrant(
	_ context.Context,
	client store.ClientRecord,
	secret store.ClientSecretMaterial,
	grant store.GrantRecord,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveClientErr != nil {
		return f.saveClientErr
	}
	if f.saveGrantErr != nil {
		return f.saveGrantErr
	}

	clientCopy := client
	oldClient := f.clients[client.ID]
	if secret.ClientSecret != "" {
		secretID := ulid.MakeSecure()
		clientCopy.ClientSecretRef = ulid.NullULID{ULID: secretID, Valid: true}
		f.clientSecrets[secretID] = secret.ClientSecret
	}
	if oldClient != nil &&
		oldClient.ClientSecretRef.Valid &&
		oldClient.ClientSecretRef != clientCopy.ClientSecretRef {
		delete(f.clientSecrets, oldClient.ClientSecretRef.ULID)
	}

	grantCopy := grant
	if current := f.grants[grant.Key]; current != nil {
		grantCopy.ID = current.ID
		currentClient := f.clients[current.OAuthClientID]
		compatible := currentClient != nil &&
			currentClient.ID == clientCopy.ID &&
			currentClient.Key == clientCopy.Key &&
			currentClient.TokenEndpointAuthMethod == clientCopy.TokenEndpointAuthMethod &&
			current.GrantType == grantCopy.GrantType &&
			slices.Equal(current.Scopes, grantCopy.Scopes)
		if compatible {
			grantCopy.TokenRef = current.TokenRef
			grantCopy.TokenExpiry = current.TokenExpiry
			grantCopy.RefreshLeaseID = current.RefreshLeaseID
			grantCopy.RefreshLeaseExpiresAt = current.RefreshLeaseExpiresAt
		} else if current.TokenRef.Valid {
			delete(f.tokens, current.TokenRef.ULID)
		}
	}

	f.clients[clientCopy.ID] = &clientCopy
	f.grants[grantCopy.Key] = &grantCopy
	f.savedClients = append(f.savedClients, clientCopy)
	f.savedGrants = append(f.savedGrants, grantCopy)
	return nil
}

func (f *fakeStorage) DeleteClient(_ context.Context, key store.ClientKey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletedClientKeys = append(f.deletedClientKeys, key)
	return nil
}

// Secrets are stored separately from client records, matching production.
func (f *fakeStorage) LoadClientSecret(_ context.Context, id ulid.ULID) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	secret, ok := f.clientSecrets[id]
	if !ok {
		return "", errors.ErrNotFound
	}
	return secret, nil
}

//=============================================================================
// Grants and Tokens
//=============================================================================

func (f *fakeStorage) LoadGrant(_ context.Context, key store.GrantKey) (*store.GrantRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.loadGrantErr != nil {
		return nil, f.loadGrantErr
	}
	grant, ok := f.grants[key]
	if !ok {
		return nil, errors.ErrNotFound
	}
	copy := *grant
	return &copy, nil
}

func (f *fakeStorage) LoadOwnerGrant(_ context.Context, ownerKind types.OwnerKind, ownerID ulid.ULID) (*store.GrantRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var match *store.GrantRecord
	for _, grant := range f.grants {
		if grant.Key.OwnerKind != ownerKind || grant.Key.OwnerID != ownerID {
			continue
		}
		if match != nil {
			return nil, errors.ErrOAuthMultipleGrants
		}
		copy := *grant
		match = &copy
	}
	if match == nil {
		return nil, errors.ErrNotFound
	}
	return match, nil
}

func (f *fakeStorage) DeleteGrant(_ context.Context, key store.GrantKey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.grants, key)
	return nil
}

// Configuration deletion removes the fake grant used by manager tests.
func (f *fakeStorage) DeleteGrantConfiguration(ctx context.Context, key store.GrantKey) error {
	return f.DeleteGrant(ctx, key)
}

// Token persistence updates both the encrypted-token lookup and the grant
// reference, as the production repository does.
func (f *fakeStorage) SaveGrantToken(_ context.Context, key store.GrantKey, token *oauth2.Token) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveTokenErr != nil {
		return f.saveTokenErr
	}
	copy := *token
	f.savedGrantTokens = append(f.savedGrantTokens, &copy)
	grant, ok := f.grants[key]
	if ok {
		tokenID := ulid.MakeSecure()
		f.tokens[tokenID] = &copy
		grant.TokenRef = ulid.NullULID{ULID: tokenID, Valid: true}
		grant.TokenExpiry = token.Expiry
	}
	return nil
}

// Removes token state from the in-memory grant while retaining configuration.
func (f *fakeStorage) ClearGrantToken(_ context.Context, key store.GrantKey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	grant, ok := f.grants[key]
	if !ok {
		return errors.ErrNotFound
	}
	if grant.TokenRef.Valid {
		delete(f.tokens, grant.TokenRef.ULID)
	}
	grant.TokenRef = ulid.NullULID{}
	grant.TokenExpiry = time.Time{}
	return nil
}

//=============================================================================
// Refresh Leases
//=============================================================================

// Simulates a distributed refresh claim and runs an optional concurrent-writer
// hook after ownership is acquired.
func (f *fakeStorage) ClaimGrantRefresh(_ context.Context, _ store.GrantKey, _ time.Duration) (*store.RefreshLease, error) {
	f.mu.Lock()
	if f.claimRefreshErr != nil {
		f.mu.Unlock()
		return nil, f.claimRefreshErr
	}
	f.refreshClaims++
	lease := f.refreshLease
	hook := f.onClaimRefresh
	f.mu.Unlock()
	if hook != nil {
		hook()
	}
	return lease, nil
}

func (f *fakeStorage) ReleaseGrantRefresh(_ context.Context, _ store.GrantKey, id ulid.ULID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.releaseRefreshErr != nil {
		return f.releaseRefreshErr
	}
	f.releases = append(f.releases, id)
	return nil
}

func (f *fakeStorage) LoadToken(_ context.Context, id ulid.ULID) (*oauth2.Token, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	token, ok := f.tokens[id]
	if !ok {
		return nil, errors.ErrNotFound
	}
	copy := *token
	return &copy, nil
}

//=============================================================================
// OAuth Flow Store Fake
//=============================================================================

// Provides an in-memory implementation of durable browser-flow persistence.
type fakeFlowStore struct {
	mu sync.Mutex

	flows     map[ulid.ULID]*store.FlowRecord
	byState   map[string]ulid.ULID
	verifiers map[ulid.ULID]string

	finished []flowFinish
	canceled []ulid.ULID
	deleted  []ulid.ULID

	createErr   error
	claimErr    error
	finishErr   error
	cancelErr   error
	verifierErr error
}

// flowFinish records one terminal flow transition made by the manager.
type flowFinish struct {
	id      ulid.ULID
	status  types.FlowStatus
	message string
}

func newFakeFlowStore() *fakeFlowStore {
	return &fakeFlowStore{
		flows:     make(map[ulid.ULID]*store.FlowRecord),
		byState:   make(map[string]ulid.ULID),
		verifiers: make(map[ulid.ULID]string),
	}
}

//=============================================================================
// Flow Records
//=============================================================================

// Verifier material stays separate from the flow record, matching production
// behavior where SQL stores only the Coffer secret reference.
func (f *fakeFlowStore) CreateFlow(_ context.Context, flow store.FlowRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.createErr != nil {
		return f.createErr
	}
	if flow.CodeVerifier != "" {
		secretID := ulid.MakeSecure()
		flow.CodeVerifierSecretRef = ulid.NullULID{ULID: secretID, Valid: true}
		f.verifiers[secretID] = flow.CodeVerifier
	}
	copy := flow
	f.flows[flow.ID] = &copy
	f.byState[string(flow.StateHash)] = flow.ID
	return nil
}

func (f *fakeFlowStore) LoadFlow(_ context.Context, owner store.GrantKey, id ulid.ULID) (*store.FlowRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	flow, ok := f.flows[id]
	if !ok ||
		flow.Owner.OwnerKind != owner.OwnerKind ||
		flow.Owner.OwnerID != owner.OwnerID {
		return nil, errors.ErrNotFound
	}
	copy := *flow
	return &copy, nil
}

func (f *fakeFlowStore) LoadCodeVerifier(_ context.Context, id ulid.ULID) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.verifierErr != nil {
		return "", f.verifierErr
	}
	value, ok := f.verifiers[id]
	if !ok {
		return "", errors.ErrNotFound
	}
	return value, nil
}

func (f *fakeFlowStore) DeleteCodeVerifier(_ context.Context, id ulid.ULID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, id)
	delete(f.verifiers, id)
	return nil
}

//=============================================================================
// Flow Lifecycle
//=============================================================================

func (f *fakeFlowStore) ClaimFlow(_ context.Context, stateHash []byte) (*store.FlowRecord, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.claimErr != nil {
		return nil, f.claimErr
	}
	id, ok := f.byState[string(stateHash)]
	if !ok {
		return nil, nil
	}
	flow := f.flows[id]
	copy := *flow
	return &copy, nil
}

func (f *fakeFlowStore) FinishFlow(_ context.Context, id ulid.ULID, status types.FlowStatus, message string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finishErr != nil {
		return f.finishErr
	}
	f.finished = append(f.finished, flowFinish{id: id, status: status, message: message})
	return nil
}

func (f *fakeFlowStore) CancelFlow(_ context.Context, _ store.GrantKey, id ulid.ULID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cancelErr != nil {
		return f.cancelErr
	}
	f.canceled = append(f.canceled, id)
	return nil
}
