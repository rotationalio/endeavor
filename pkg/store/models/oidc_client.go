package models

import (
	"database/sql"

	storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// OIDCClient stores reusable issuer and client-registration metadata.
//
// ClientSecretID references encrypted material in coffer_secrets. OAuth
// tokens are owned by IntegrationClient rather than by this registration.
//
// TODO: implement tidal.Model, tidal.Preparer, and tidal.Validator methods,
// including scan/field/parameter definitions, validation, comparison, and
// equality behavior.
type OIDCClient struct {
	tidal.BaseModel
	Issuer               string
	ClientID             sql.NullString
	ClientSecretID       ulid.NullULID
	Registration         storeoauth.RegistrationType
	AuthEndpoint         sql.NullString
	TokenEndpoint        sql.NullString
	RegistrationEndpoint sql.NullString
	Scopes               fields.NullStringArray
}
