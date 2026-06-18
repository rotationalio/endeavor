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

var (
	_ tidal.Model     = (*Provider)(nil)
	_ tidal.Preparer  = (*Provider)(nil)
	_ tidal.Validator = (*Provider)(nil)
)

//===========================================================================
// Provider Model Methods
//===========================================================================

var providerFields = [16]string{
	"id",
	"name",
	"slug",
	"link",
	"description",
	"provider_type",
	"endpoint",
	"api_type",
	"catalog_url",
	"catalog_cached",
	"auth_type",
	"credentials",
	"extra",
	"usage_id",
	"created",
	"modified",
}

// Scan reads a provider row from the database.
func (p *Provider) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&p.ID,
		&p.Name,
		&p.Slug,
		&p.Link,
		&p.Description,
		&p.ProviderType,
		&p.Endpoint,
		&p.APIType,
		&p.CatalogURL,
		&p.CatalogCached,
		&p.AuthType,
		&p.Credentials,
		&p.Extra,
		&p.UsageID,
		&p.Created,
		&p.Modified,
	)
}

// Fields returns the provider columns for the given operation.
func (p *Provider) Fields(_ tidal.Operation) []string {
	return providerFields[:]
}

// Params returns named arguments for insert and update operations.
func (p *Provider) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: p.ID},
			{Name: "name", Value: p.Name},
			{Name: "slug", Value: p.Slug},
			{Name: "link", Value: p.Link},
			{Name: "description", Value: p.Description},
			{Name: "provider_type", Value: p.ProviderType},
			{Name: "endpoint", Value: p.Endpoint},
			{Name: "api_type", Value: p.APIType},
			{Name: "catalog_url", Value: p.CatalogURL},
			{Name: "catalog_cached", Value: p.CatalogCached},
			{Name: "auth_type", Value: p.AuthType},
			{Name: "credentials", Value: p.Credentials},
			{Name: "extra", Value: p.Extra},
			{Name: "usage_id", Value: p.UsageID},
			{Name: "modified", Value: p.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: p.ID},
			{Name: "name", Value: p.Name},
			{Name: "slug", Value: p.Slug},
			{Name: "link", Value: p.Link},
			{Name: "description", Value: p.Description},
			{Name: "provider_type", Value: p.ProviderType},
			{Name: "endpoint", Value: p.Endpoint},
			{Name: "api_type", Value: p.APIType},
			{Name: "catalog_url", Value: p.CatalogURL},
			{Name: "catalog_cached", Value: p.CatalogCached},
			{Name: "auth_type", Value: p.AuthType},
			{Name: "credentials", Value: p.Credentials},
			{Name: "extra", Value: p.Extra},
			{Name: "usage_id", Value: p.UsageID},
			{Name: "created", Value: p.Created},
			{Name: "modified", Value: p.Modified},
		}
	}
}

// Prepare sets base timestamps and slug defaults before persistence.
func (p *Provider) Prepare(op tidal.Operation) {
	p.BaseModel.Prepare(op)

	if p.Slug == "" && p.Name != "" {
		p.Slug = slugify.Slugify(p.Name)
	}
}

// Validate checks required fields and VARCHAR limits before persistence.
func (p *Provider) Validate(op tidal.Operation) (err error) {
	if err = p.BaseModel.Validate(op); err != nil {
		return err
	}

	if p.Name != "" && p.Slug == "" {
		err = errors.Join(err, errors.ErrEmptySlug)
	}

	return joinValidation(err,
		requireNonEmpty(p.Name),
		requireNonEmpty(p.Slug),
		requireNonEmpty(p.Endpoint),
		requireNonEmpty(p.CatalogURL),
		requireMaxLength(p.Name, maxVarchar256),
		requireMaxLength(p.Slug, maxVarchar256),
		requireMaxLength(p.Endpoint, maxVarchar2000),
		requireMaxLength(p.CatalogURL, maxVarchar2000),
		requireNullStringMaxLength(p.Link, maxVarchar2000),
	)
}
