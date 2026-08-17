package oauth

import (
	"context"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

// fakeStorage is an in-memory Storage implementation that records calls and
// allows each OAuth manager test to control persistence outcomes independently.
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
}

// newFakeStorage creates an empty storage fake with all persistence buckets
// initialized.
func newFakeStorage() *fakeStorage {
	return &fakeStorage{
		clients:       make(map[ulid.ULID]*store.ClientRecord),
		grants:        make(map[store.GrantKey]*store.GrantRecord),
		tokens:        make(map[ulid.ULID]*oauth2.Token),
		clientSecrets: make(map[ulid.ULID]string),
	}
}

// LoadClient supports both exact lookup and the issuer/registration lookup
// used when Configure reuses a dynamic registration.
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

// LoadClientByID returns a copy of the client associated with a persisted ID.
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

// SaveClient records the client identity so tests can compare the saved ID
// with a pre-existing registration and supports later fake lookups.
func (f *fakeStorage) SaveClient(_ context.Context, client store.ClientRecord, _ store.ClientSecretMaterial) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveClientErr != nil {
		return f.saveClientErr
	}
	copy := client
	f.clients[client.ID] = &copy
	f.savedClients = append(f.savedClients, client)
	return nil
}

// DeleteClient records the requested key for deletion-path assertions.
func (f *fakeStorage) DeleteClient(_ context.Context, key store.ClientKey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deletedClientKeys = append(f.deletedClientKeys, key)
	return nil
}

// LoadClientSecret returns the configured secret material for client-auth
// tests; the fake stores the value separately from client metadata.
func (f *fakeStorage) LoadClientSecret(_ context.Context, id ulid.ULID) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	secret, ok := f.clientSecrets[id]
	if !ok {
		return "", errors.ErrNotFound
	}
	return secret, nil
}

// LoadGrant returns a copy of the owner/resource grant without exposing the
// fake's mutable record to the caller.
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

// SaveGrant records the grant write and updates the fake lookup table.
func (f *fakeStorage) SaveGrant(_ context.Context, grant store.GrantRecord) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.saveGrantErr != nil {
		return f.saveGrantErr
	}
	copy := grant
	f.grants[grant.Key] = &copy
	f.savedGrants = append(f.savedGrants, grant)
	return nil
}

// DeleteGrant removes the grant from subsequent fake lookups.
func (f *fakeStorage) DeleteGrant(_ context.Context, key store.GrantKey) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.grants, key)
	return nil
}

// SaveGrantToken records token persistence and updates the grant's expiry,
// which is the state observed by refresh-related tests.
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
		grant.TokenExpiry = token.Expiry
	}
	return nil
}

// ClaimGrantRefresh returns the configured lease or error and counts claims so
// tests can verify whether the refresh path was entered.
func (f *fakeStorage) ClaimGrantRefresh(_ context.Context, _ store.GrantKey, _ time.Duration) (*store.RefreshLease, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.claimRefreshErr != nil {
		return nil, f.claimRefreshErr
	}
	f.refreshClaims++
	return f.refreshLease, nil
}

// ReleaseGrantRefresh records successful lease cleanup and can inject a
// release error for cleanup-path tests.
func (f *fakeStorage) ReleaseGrantRefresh(_ context.Context, _ store.GrantKey, id ulid.ULID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.releaseRefreshErr != nil {
		return f.releaseRefreshErr
	}
	f.releases = append(f.releases, id)
	return nil
}

// LoadToken returns a copy of the token associated with a grant reference.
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

// fakeFlowStore models durable flow storage while exposing the lifecycle
// transitions that tests need to assert.
type fakeFlowStore struct {
	mu sync.Mutex

	flows       map[ulid.ULID]*store.FlowRecord
	byState     map[string]ulid.ULID
	verifiers   map[ulid.ULID]string
	finished    []flowFinish
	canceled    []ulid.ULID
	deleted     []ulid.ULID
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

// newFakeFlowStore creates an empty flow fake with verifier and state indexes.
func newFakeFlowStore() *fakeFlowStore {
	return &fakeFlowStore{
		flows:     make(map[ulid.ULID]*store.FlowRecord),
		byState:   make(map[string]ulid.ULID),
		verifiers: make(map[ulid.ULID]string),
	}
}

// CreateFlow keeps verifier material separate from the flow record, matching
// production behavior where SQL stores only the Coffer secret reference.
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

// LoadFlow enforces the owner scope that production flow lookup requires.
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

// LoadCodeVerifier retrieves verifier material from the fake Coffer boundary.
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

// DeleteCodeVerifier records and removes verifier cleanup.
func (f *fakeFlowStore) DeleteCodeVerifier(_ context.Context, id ulid.ULID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, id)
	delete(f.verifiers, id)
	return nil
}

// ClaimFlow resolves a callback state to its durable flow record.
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

// FinishFlow records the terminal status and error message supplied by the
// manager.
func (f *fakeFlowStore) FinishFlow(_ context.Context, id ulid.ULID, status types.FlowStatus, message string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.finishErr != nil {
		return f.finishErr
	}
	f.finished = append(f.finished, flowFinish{id: id, status: status, message: message})
	return nil
}

// CancelFlow records owner-scoped cancellation.
func (f *fakeFlowStore) CancelFlow(_ context.Context, _ store.GrantKey, id ulid.ULID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.cancelErr != nil {
		return f.cancelErr
	}
	f.canceled = append(f.canceled, id)
	return nil
}
