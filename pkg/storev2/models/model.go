package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Models are the specific instances of LLMs, VLMs, and other AI services that providers
// offer. Models are used by tasks to perform inferences and AI generations.
type Model struct {
	tidal.BaseModel
	ProviderID     ulid.NullULID          // The ID of the provider that hosts this model
	Name           string                 // Name of the model
	Slug           string                 // Slug for reference in URLs
	Description    string                 // Brief description of the model
	Links          fields.NullJSONB       // Related links for the model
	Author         sql.NullString         // The author or organization that created the model
	Published      sql.NullTime           // The date the model was published
	LicenseID      ulid.NullULID          // The ID of the license that governs use of this model
	InputModality  sql.NullInt16          // The input modalities supported by the model
	OutputModality sql.NullInt16          // The output modalities supported by the model
	Architecture   fields.NullJSONB       // Model architecture metadata
	Size           sql.NullString         // Human-readable model size
	ContextSize    sql.NullInt32          // Maximum context size in tokens
	Parameters     fields.NullJSONB       // Model parameters and configuration
	Pricing        fields.NullJSONB       // Provider pricing metadata
	InputCost      sql.NullFloat64        // Estimated cost per unit of input tokens
	OutputCost     sql.NullFloat64        // Estimated cost per unit of output tokens
	TPMLimit       sql.NullInt32          // Tokens per minute rate limit
	RPMLimit       sql.NullInt32          // Requests per minute rate limit
	Limits         fields.NullJSONB       // Additional rate or usage limits
	IsModerated    sql.NullBool           // Whether the provider moderates model outputs
	EnergyUsage    fields.NullJSONB       // Energy usage metadata for the model
	APIType        client.APIType         // Model-specific API; unknown inherits Provider.APIType
	Endpoint       sql.NullString         // Override endpoint URL for the model
	AuthType       client.CredentialsType // The authentication method used to access the model
	Credentials    ulid.NullULID          // The ID of the credentials used to access the model
	UsageID        ulid.NullULID          // The ID of the cached usage aggregate for this model

	// Associations
	Provider *Provider // The provider that hosts this model
	License  *License  // The license that governs use of this model
}
