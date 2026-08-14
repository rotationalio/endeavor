package models

import (
	"database/sql"
	"time"

	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// OAuthFlow stores one durable, single-use browser authorization flow.
//
// TODO: implement tidal.Model, tidal.Preparer, and tidal.Validator methods,
// including scan/field/parameter definitions, validation, comparison, and
// equality behavior.
type OAuthFlow struct {
	tidal.BaseModel
	OwnerKind              storeoauth.OwnerKind
	OwnerID                string
	OIDCClientID           ulid.ULID
	Resource               string
	StateHash              []byte
	CodeVerifierCiphertext []byte
	RedirectURL            string
	AuthorizationURL       string
	Status                 storeoauth.FlowStatus
	Error                  sql.NullString
	ExpiresAt              time.Time
	ClaimedAt              sql.NullTime
	ClaimExpiresAt         sql.NullTime
}
