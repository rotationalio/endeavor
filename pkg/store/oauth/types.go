package oauth

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"
)

// ClientKey identifies a reusable OIDC client registration.
type ClientKey struct {
	Issuer       string
	ClientID     string
	Registration types.RegistrationType
}

// GrantKey identifies an owner's OAuth grant for a protected resource.
type GrantKey struct {
	OwnerKind types.OwnerKind
	OwnerID   ulid.ULID
	Resource  string
}

// ClientRecord contains non-secret OIDC registration metadata and a reference
// to the encrypted client secret.
type ClientRecord struct {
	ID                      ulid.ULID
	Key                     ClientKey
	ClientSecretRef         ulid.NullULID
	AuthorizationEndpoint   string
	TokenEndpoint           string
	RegistrationEndpoint    string
	TokenEndpointAuthMethod types.TokenEndpointAuthMethod
	Scopes                  []string
	Modified                time.Time
}

// GrantRecord contains owner-specific token-grant metadata.
type GrantRecord struct {
	ID                    ulid.ULID
	Key                   GrantKey
	OAuthClientID         ulid.ULID
	GrantType             types.GrantType
	TokenRef              ulid.NullULID
	Scopes                []string
	TokenExpiry           time.Time
	RefreshLeaseID        ulid.NullULID
	RefreshLeaseExpiresAt time.Time
	Modified              time.Time
}

// RefreshLease identifies a grant refresh claim and its expiry.
type RefreshLease struct {
	ID        ulid.ULID
	ExpiresAt time.Time
}

// ClientSecretMaterial is supplied when a client secret must be persisted.
type ClientSecretMaterial struct {
	ClientSecret string
}

// FlowRecord is the durable state for one browser authorization flow.
type FlowRecord struct {
	ID                    ulid.ULID
	Owner                 GrantKey
	OAuthClientID         ulid.ULID
	FlowKind              types.FlowKind
	GrantType             types.GrantType
	StateHash             []byte
	CodeVerifierSecretRef ulid.NullULID
	CodeVerifier          string
	RedirectURL           string
	AuthorizationURL      string
	Status                types.FlowStatus
	Error                 string
	ExpiresAt             time.Time
	ClaimedAt             time.Time
	ClaimExpiresAt        time.Time
}

// Storage persists reusable client registrations, owner grants, and tokens.
type Storage interface {
	LoadClient(context.Context, ClientKey) (*ClientRecord, error)
	LoadClientByID(context.Context, ulid.ULID) (*ClientRecord, error)
	SaveClientGrant(context.Context, ClientRecord, ClientSecretMaterial, GrantRecord) error
	DeleteClient(context.Context, ClientKey) error
	LoadClientSecret(context.Context, ulid.ULID) (string, error)

	LoadGrant(context.Context, GrantKey) (*GrantRecord, error)
	LoadOwnerGrant(context.Context, types.OwnerKind, ulid.ULID) (*GrantRecord, error)
	DeleteGrant(context.Context, GrantKey) error
	DeleteGrantConfiguration(context.Context, GrantKey) error
	SaveGrantToken(context.Context, GrantKey, *oauth2.Token) error
	ClearGrantToken(context.Context, GrantKey) error
	ClaimGrantRefresh(context.Context, GrantKey, time.Duration) (*RefreshLease, error)
	ReleaseGrantRefresh(context.Context, GrantKey, ulid.ULID) error

	LoadToken(context.Context, ulid.ULID) (*oauth2.Token, error)
}

// FlowStore coordinates short-lived OAuth browser flows across Endeavor
// instances. ClaimFlow must atomically claim one unexpired awaiting flow using
// backend-controlled time.
type FlowStore interface {
	CreateFlow(context.Context, FlowRecord) error
	LoadFlow(context.Context, GrantKey, ulid.ULID) (*FlowRecord, error)
	LoadCodeVerifier(context.Context, ulid.ULID) (string, error)
	DeleteCodeVerifier(context.Context, ulid.ULID) error
	ClaimFlow(context.Context, []byte) (*FlowRecord, error)
	FinishFlow(context.Context, ulid.ULID, types.FlowStatus, string) error
	CancelFlow(context.Context, GrantKey, ulid.ULID) error
}

// FlowStoreBackend contains the operations whose concurrency semantics depend
// on the database backend. PostgreSQL implements these with row locks and
// SQLite implements them with the existing store key-lock mechanism.
type FlowStoreBackend interface {
	ClaimFlow([]byte) (*FlowRecord, error)
	FinishFlow(ulid.ULID, types.FlowStatus, string) error
	CancelFlow(GrantKey, ulid.ULID) error
}

// GrantStoreBackend contains backend-specific atomic refresh-lease operations.
// The backend owns the current time; duration only controls the new lease
// lifetime. PostgreSQL uses conditional row updates/locks, while SQLite uses
// the existing store key-lock mechanism.
type GrantStoreBackend interface {
	ClaimGrantRefresh(GrantKey, time.Duration) (*RefreshLease, error)
	ReleaseGrantRefresh(GrantKey, ulid.ULID) error
}
