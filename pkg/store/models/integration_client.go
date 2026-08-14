package models

import (
	"database/sql"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// IntegrationClient binds an integration to a reusable OIDC client and owns
// the integration-specific token grant for one protected resource.
//
// TODO: implement tidal.Model, tidal.Preparer, and tidal.Validator methods,
// including scan/field/parameter definitions, validation, comparison, and
// equality behavior.
type IntegrationClient struct {
	tidal.BaseModel
	IntegrationID ulid.ULID
	OIDCClientID  ulid.ULID
	Resource      string
	TokenSecretID ulid.NullULID
	Scopes        fields.NullStringArray
	TokenExpiry   sql.NullTime
}
