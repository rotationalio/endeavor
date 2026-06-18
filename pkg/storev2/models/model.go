package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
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

var (
	_ tidal.Model     = (*Model)(nil)
	_ tidal.Preparer  = (*Model)(nil)
	_ tidal.Validator = (*Model)(nil)
)

//===========================================================================
// Model Model Methods
//===========================================================================

var modelFields = [30]string{
	"id",
	"provider_id",
	"name",
	"slug",
	"description",
	"links",
	"author",
	"published",
	"license_id",
	"input_modality",
	"output_modality",
	"architecture",
	"size",
	"context_size",
	"parameters",
	"pricing",
	"input_cost",
	"output_cost",
	"tpm_limit",
	"rpm_limit",
	"limits",
	"is_moderated",
	"energy_usage",
	"api_type",
	"endpoint",
	"auth_type",
	"credentials",
	"usage_id",
	"created",
	"modified",
}

// Scan reads a model row from the database.
func (m *Model) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.ProviderID,
		&m.Name,
		&m.Slug,
		&m.Description,
		&m.Links,
		&m.Author,
		&m.Published,
		&m.LicenseID,
		&m.InputModality,
		&m.OutputModality,
		&m.Architecture,
		&m.Size,
		&m.ContextSize,
		&m.Parameters,
		&m.Pricing,
		&m.InputCost,
		&m.OutputCost,
		&m.TPMLimit,
		&m.RPMLimit,
		&m.Limits,
		&m.IsModerated,
		&m.EnergyUsage,
		&m.APIType,
		&m.Endpoint,
		&m.AuthType,
		&m.Credentials,
		&m.UsageID,
		&m.Created,
		&m.Modified,
	)
}

// Fields returns the model columns for the given operation.
func (m *Model) Fields(_ tidal.Operation) []string {
	return modelFields[:]
}

// Params returns named arguments for insert and update operations.
func (m *Model) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "provider_id", Value: m.ProviderID},
			{Name: "name", Value: m.Name},
			{Name: "slug", Value: m.Slug},
			{Name: "description", Value: m.Description},
			{Name: "links", Value: m.Links},
			{Name: "author", Value: m.Author},
			{Name: "published", Value: m.Published},
			{Name: "license_id", Value: m.LicenseID},
			{Name: "input_modality", Value: m.InputModality},
			{Name: "output_modality", Value: m.OutputModality},
			{Name: "architecture", Value: m.Architecture},
			{Name: "size", Value: m.Size},
			{Name: "context_size", Value: m.ContextSize},
			{Name: "parameters", Value: m.Parameters},
			{Name: "pricing", Value: m.Pricing},
			{Name: "input_cost", Value: m.InputCost},
			{Name: "output_cost", Value: m.OutputCost},
			{Name: "tpm_limit", Value: m.TPMLimit},
			{Name: "rpm_limit", Value: m.RPMLimit},
			{Name: "limits", Value: m.Limits},
			{Name: "is_moderated", Value: m.IsModerated},
			{Name: "energy_usage", Value: m.EnergyUsage},
			{Name: "api_type", Value: m.APIType},
			{Name: "endpoint", Value: m.Endpoint},
			{Name: "auth_type", Value: m.AuthType},
			{Name: "credentials", Value: m.Credentials},
			{Name: "usage_id", Value: m.UsageID},
			{Name: "modified", Value: m.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: m.ID},
			{Name: "provider_id", Value: m.ProviderID},
			{Name: "name", Value: m.Name},
			{Name: "slug", Value: m.Slug},
			{Name: "description", Value: m.Description},
			{Name: "links", Value: m.Links},
			{Name: "author", Value: m.Author},
			{Name: "published", Value: m.Published},
			{Name: "license_id", Value: m.LicenseID},
			{Name: "input_modality", Value: m.InputModality},
			{Name: "output_modality", Value: m.OutputModality},
			{Name: "architecture", Value: m.Architecture},
			{Name: "size", Value: m.Size},
			{Name: "context_size", Value: m.ContextSize},
			{Name: "parameters", Value: m.Parameters},
			{Name: "pricing", Value: m.Pricing},
			{Name: "input_cost", Value: m.InputCost},
			{Name: "output_cost", Value: m.OutputCost},
			{Name: "tpm_limit", Value: m.TPMLimit},
			{Name: "rpm_limit", Value: m.RPMLimit},
			{Name: "limits", Value: m.Limits},
			{Name: "is_moderated", Value: m.IsModerated},
			{Name: "energy_usage", Value: m.EnergyUsage},
			{Name: "api_type", Value: m.APIType},
			{Name: "endpoint", Value: m.Endpoint},
			{Name: "auth_type", Value: m.AuthType},
			{Name: "credentials", Value: m.Credentials},
			{Name: "usage_id", Value: m.UsageID},
			{Name: "created", Value: m.Created},
			{Name: "modified", Value: m.Modified},
		}
	}
}

// Prepare sets base timestamps and slug defaults before persistence.
func (m *Model) Prepare(op tidal.Operation) {
	m.BaseModel.Prepare(op)

	if m.Slug == "" && m.Name != "" {
		m.Slug = slugify.Slugify(m.Name)
	}
}

// Validate checks required fields and VARCHAR limits before persistence.
func (m *Model) Validate(op tidal.Operation) (err error) {
	if err = m.BaseModel.Validate(op); err != nil {
		return err
	}

	if m.Name != "" && m.Slug == "" {
		err = errors.Join(err, errors.ErrEmptySlug)
	}

	return joinValidation(err,
		requireNonEmpty(m.Name),
		requireNonEmpty(m.Slug),
		requireMaxLength(m.Name, maxVarchar256),
		requireMaxLength(m.Slug, maxVarchar256),
		requireNullStringMaxLength(m.Author, maxVarchar512),
		requireNullStringMaxLength(m.Size, maxVarchar64),
		requireNullStringMaxLength(m.Endpoint, maxVarchar2000),
	)
}
