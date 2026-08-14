package oauth

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

//=============================================================================
// Repository
//=============================================================================

// Repository is the transaction-scoped implementation seam for OAuth
// persistence.
//
// TODO: implement each operation by delegating to the corresponding
// pkg/store/crud tidal.CRUD instance and existing Coffer store methods.
type Repository struct {
	tx conn.Tx
}

// NewRepository constructs an OAuth repository over an existing store
// transaction.
func NewRepository(tx conn.Tx) *Repository {
	return &Repository{tx: tx}
}

var (
	_ Storage   = (*Repository)(nil)
	_ FlowStore = (*Repository)(nil)
)

//=============================================================================
// Registration and Token Storage
//=============================================================================

// LoadClient retrieves a reusable OIDC client registration.
func (r *Repository) LoadClient(context.Context, ClientKey) (*ClientRecord, error) {
	// TODO: delegate retrieval to crud.OIDCClients.
	return nil, errors.ErrNotImplemented
}

// SaveClient persists registration metadata and encrypted client-secret
// material.
func (r *Repository) SaveClient(context.Context, ClientRecord, ClientSecretMaterial) error {
	// TODO: use Coffer storage, then delegate persistence to crud.OIDCClients.
	return errors.ErrNotImplemented
}

// LoadBinding retrieves an owner's binding for a protected resource.
func (r *Repository) LoadBinding(context.Context, GrantKey) (*GrantRecord, error) {
	// TODO: delegate retrieval to crud.IntegrationClients.
	return nil, errors.ErrNotImplemented
}

// SaveBinding persists an owner binding without changing its token.
func (r *Repository) SaveBinding(context.Context, GrantRecord) error {
	// TODO: delegate persistence to crud.IntegrationClients.
	return errors.ErrNotImplemented
}

// SaveBindingToken encrypts and persists a token grant together with its
// owner-binding reference and expiry.
func (r *Repository) SaveBindingToken(context.Context, GrantKey, *oauth2.Token) error {
	// TODO: use Coffer storage and crud.IntegrationClients in one transaction.
	return errors.ErrNotImplemented
}

// ClaimGrantRefresh claims the right to refresh a grant until expiresAt.
func (r *Repository) ClaimGrantRefresh(_ context.Context, grant GrantKey, now, expiresAt time.Time) (*RefreshLease, error) {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(GrantStoreBackend); ok {
		return backend.ClaimGrantRefresh(grant, now, expiresAt)
	}
	return nil, errors.ErrNotImplemented
}

// ReleaseGrantRefresh releases a refresh lease only when it matches leaseID.
func (r *Repository) ReleaseGrantRefresh(_ context.Context, grant GrantKey, leaseID ulid.ULID) error {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(GrantStoreBackend); ok {
		return backend.ReleaseGrantRefresh(grant, leaseID)
	}
	return errors.ErrNotImplemented
}

// DeleteBinding removes an owner's binding and releases its token reference.
func (r *Repository) DeleteBinding(context.Context, GrantKey) error {
	// TODO: delegate deletion to crud.IntegrationClients while respecting
	// Coffer references.
	return errors.ErrNotImplemented
}

// LoadToken retrieves and decrypts a token referenced by a binding.
func (r *Repository) LoadToken(context.Context, ulid.ULID) (*oauth2.Token, error) {
	// TODO: delegate retrieval to the existing Coffer store and decrypt it.
	return nil, errors.ErrNotImplemented
}

// SaveToken persists a token against an existing secret reference.
func (r *Repository) SaveToken(context.Context, ulid.ULID, *oauth2.Token) error {
	// TODO: delegate replacement to the existing Coffer store.
	return errors.ErrNotImplemented
}

// DeleteClient removes a reusable OIDC client registration.
func (r *Repository) DeleteClient(context.Context, ClientKey) error {
	// TODO: delegate deletion to crud.OIDCClients after dependent bindings
	// are released.
	return errors.ErrNotImplemented
}

//=============================================================================
// Browser Flow Storage
//=============================================================================

// CreateFlow persists a new awaiting authorization flow.
func (r *Repository) CreateFlow(context.Context, FlowRecord) error {
	// TODO: delegate insertion to crud.OAuthFlows.
	return errors.ErrNotImplemented
}

// ClaimFlow atomically claims one unexpired awaiting authorization flow.
func (r *Repository) ClaimFlow(_ context.Context, stateHash []byte, now time.Time) (*FlowRecord, error) {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(FlowStoreBackend); ok {
		return backend.ClaimFlow(stateHash, now)
	}
	return nil, errors.ErrNotImplemented
}

// FinishFlow records a terminal flow status and error.
func (r *Repository) FinishFlow(_ context.Context, flowID ulid.ULID, status FlowStatus, message string) error {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(FlowStoreBackend); ok {
		return backend.FinishFlow(flowID, status, message)
	}
	return errors.ErrNotImplemented
}

// LoadFlow retrieves an owner-scoped browser flow.
func (r *Repository) LoadFlow(context.Context, GrantKey, ulid.ULID) (*FlowRecord, error) {
	// TODO: delegate retrieval to crud.OAuthFlows.
	return nil, errors.ErrNotImplemented
}

// CancelFlow transitions an owner-scoped pending flow to canceled.
func (r *Repository) CancelFlow(_ context.Context, grant GrantKey, flowID ulid.ULID) error {
	// NOTE: this must be implemented in the backend to support atomicity; do
	// not implement it here.
	if backend, ok := r.tx.(FlowStoreBackend); ok {
		return backend.CancelFlow(grant, flowID)
	}
	return errors.ErrNotImplemented
}
