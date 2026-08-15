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
	ID                    ulid.ULID
	Key                   ClientKey
	ClientSecretRef       ulid.NullULID
	AuthorizationEndpoint string
	TokenEndpoint         string
	RegistrationEndpoint  string
	Scopes                []string
	Modified              time.Time
}

// GrantRecord contains owner-specific token-grant metadata.
type GrantRecord struct {
	ID           ulid.ULID
	Key          GrantKey
	OIDCClientID ulid.ULID
	TokenRef     ulid.NullULID
	Scopes       []string
	TokenExpiry  time.Time
	Modified     time.Time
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
	ID                     ulid.ULID
	Owner                  GrantKey
	OIDCClientID           ulid.ULID
	StateHash              []byte
	CodeVerifierCiphertext []byte
	RedirectURL            string
	Resource               string
	AuthorizationURL       string
	Status                 types.FlowStatus
	Error                  string
	ExpiresAt              time.Time
	ClaimedAt              time.Time
	ClaimExpiresAt         time.Time
}

// Storage persists reusable client registrations, owner bindings, and tokens.
type Storage interface {
	LoadClient(context.Context, ClientKey) (*ClientRecord, error)
	LoadClientByID(context.Context, ulid.ULID) (*ClientRecord, error)
	SaveClient(context.Context, ClientRecord, ClientSecretMaterial) error
	LoadClientSecret(context.Context, ulid.ULID) (string, error)
	LoadBinding(context.Context, GrantKey) (*GrantRecord, error)
	SaveBinding(context.Context, GrantRecord) error
	SaveBindingToken(context.Context, GrantKey, *oauth2.Token) error
	ClaimGrantRefresh(context.Context, GrantKey, time.Time, time.Time) (*RefreshLease, error)
	ReleaseGrantRefresh(context.Context, GrantKey, ulid.ULID) error
	DeleteBinding(context.Context, GrantKey) error
	LoadToken(context.Context, ulid.ULID) (*oauth2.Token, error)
	SaveToken(context.Context, ulid.ULID, *oauth2.Token) error
	DeleteClient(context.Context, ClientKey) error
}

// FlowStore coordinates short-lived OAuth browser flows across Endeavor
// instances. ClaimFlow must atomically claim one unexpired awaiting flow.
type FlowStore interface {
	CreateFlow(context.Context, FlowRecord) error
	ClaimFlow(context.Context, []byte, time.Time) (*FlowRecord, error)
	FinishFlow(context.Context, ulid.ULID, types.FlowStatus, string) error
	LoadFlow(context.Context, GrantKey, ulid.ULID) (*FlowRecord, error)
	CancelFlow(context.Context, GrantKey, ulid.ULID) error
}

// FlowStoreBackend contains the operations whose concurrency semantics depend
// on the database backend. PostgreSQL implements these with row locks and
// SQLite implements them with the existing store key-lock mechanism.
type FlowStoreBackend interface {
	ClaimFlow([]byte, time.Time) (*FlowRecord, error)
	FinishFlow(ulid.ULID, types.FlowStatus, string) error
	CancelFlow(GrantKey, ulid.ULID) error
}

// GrantStoreBackend contains backend-specific atomic refresh-lease operations.
// PostgreSQL uses conditional row updates/locks; SQLite uses the existing
// store key-lock mechanism.
type GrantStoreBackend interface {
	ClaimGrantRefresh(GrantKey, time.Time, time.Time) (*RefreshLease, error)
	ReleaseGrantRefresh(GrantKey, ulid.ULID) error
}
