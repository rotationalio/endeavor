package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Providers are the external services that Endeavor uses to access LLMs, VLMs, and
// other AI services including statistical model execution. The Provider defines the
// access credentials, endpoint(s), and other configuration so that Endeavor can
// successfully invoke the provider services.
type Provider struct {
	tidal.BaseModel
	Name          string                 // Name of the provider
	Slug          string                 // Slug for reference in URLs
	Link          sql.NullString         // Link to the provider's website or documentation
	Description   sql.NullString         // Brief description of the provider
	ProviderType  client.ProviderType    // External provider identity (catalog, pricing, usage, account)
	Endpoint      string                 // The endpoint URL for the provider API
	APIType       client.APIType         // Default Horizon API surface for inference; unknown inherits default provider api type
	CatalogURL    string                 // The URL for the provider's model catalog
	CatalogCached sql.NullTime           // When the model catalog was last cached
	AuthType      client.CredentialsType // The authentication method used by the provider
	Credentials   ulid.NullULID          // The purser secret ID for credentials used to access the provider
	Extra         fields.NullJSONB       // Additional provider-specific configuration
	UsageID       ulid.NullULID          // The ID of the cached usage aggregate for this provider
}
