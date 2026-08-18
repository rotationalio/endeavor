package models

import (
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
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
	Name          string             // Name of the provider
	Slug          string             // Slug for reference in URLs
	Link          sql.NullString     // Link to the provider's website or documentation
	Description   sql.NullString     // Brief description of the provider
	ProviderType  types.ProviderType // External provider identity (catalog, pricing, usage, account)
	Endpoint      string             // The endpoint URL for the provider API
	APIType       types.APIType      // Default Horizon API surface for inference; unknown inherits default provider api type
	CatalogURL    string             // The URL for the provider's model catalog
	ImagesURL     string             // The URL for the provider's image generation API
	CatalogCached fields.Timestamp   // When the model catalog was last cached (zero = never)
	Extra         fields.NullJSONB   // Additional provider-specific configuration
	UsageID       ulid.NullULID      // The ID of the cached usage aggregate for this provider
	Status        types.Status       // Current provider connection status.
	IsDefault     bool               // Whether this is the global default provider.
}

var (
	_ tidal.Model     = (*Provider)(nil)
	_ tidal.Preparer  = (*Provider)(nil)
	_ tidal.Validator = (*Provider)(nil)
)

//===========================================================================
// Provider Model Methods
//===========================================================================

var providerFields = [17]string{
	"id",
	"name",
	"slug",
	"link",
	"description",
	"provider_type",
	"endpoint",
	"api_type",
	"catalog_url",
	"images_url",
	"catalog_cached",
	"extra",
	"usage_id",
	"status",
	"is_default",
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
		&p.ImagesURL,
		&p.CatalogCached,
		&p.Extra,
		&p.UsageID,
		&p.Status,
		&p.IsDefault,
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
			{Name: "images_url", Value: p.ImagesURL},
			{Name: "catalog_cached", Value: p.CatalogCached},
			{Name: "extra", Value: p.Extra},
			{Name: "usage_id", Value: p.UsageID},
			{Name: "status", Value: p.Status},
			{Name: "is_default", Value: p.IsDefault},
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
			{Name: "images_url", Value: p.ImagesURL},
			{Name: "catalog_cached", Value: p.CatalogCached},
			{Name: "extra", Value: p.Extra},
			{Name: "usage_id", Value: p.UsageID},
			{Name: "status", Value: p.Status},
			{Name: "is_default", Value: p.IsDefault},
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

	return joinValidation(err,
		requireSlugWhenName(p.Name, p.Slug),
		requireNonEmpty(p.Name),
		requireNonEmpty(p.Slug),
		requireNonEmpty(p.Endpoint),
		requireNonEmpty(p.CatalogURL),
		requireNonEmpty(p.ImagesURL),
		requireMaxLength(p.Name, maxVarchar256),
		requireMaxLength(p.Slug, maxVarchar256),
		requireMaxLength(p.Endpoint, maxVarchar2000),
		requireMaxLength(p.CatalogURL, maxVarchar2000),
		requireMaxLength(p.ImagesURL, maxVarchar2000),
		requireNullStringMaxLength(p.Link, maxVarchar2000),
	)
}

// Compare provides a stable total ordering over all persisted Provider fields.
func (p *Provider) Compare(other *Provider) int {
	if p == nil || other == nil {
		if p == other {
			return 0
		}
		if p == nil {
			return -1
		}
		return 1
	}

	if c := p.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(p.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(p.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(p.Link, other.Link); c != 0 {
		return c
	}
	if c := CompareNullString(p.Description, other.Description); c != 0 {
		return c
	}
	if c := CompareInt64(int64(p.ProviderType), int64(other.ProviderType)); c != 0 {
		return c
	}
	if c := strings.Compare(p.Endpoint, other.Endpoint); c != 0 {
		return c
	}
	if c := CompareInt64(int64(p.APIType), int64(other.APIType)); c != 0 {
		return c
	}
	if c := strings.Compare(p.CatalogURL, other.CatalogURL); c != 0 {
		return c
	}
	if c := strings.Compare(p.ImagesURL, other.ImagesURL); c != 0 {
		return c
	}
	if c := p.CatalogCached.Compare(other.CatalogCached); c != 0 {
		return c
	}
	if c := CompareNullJSONB(p.Extra, other.Extra); c != 0 {
		return c
	}
	if c := CompareNullULID(p.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := CompareInt64(int64(p.Status), int64(other.Status)); c != 0 {
		return c
	}
	if c := CompareBool(p.IsDefault, other.IsDefault); c != 0 {
		return c
	}
	if c := p.Created.Compare(other.Created); c != 0 {
		return c
	}
	return p.Modified.Compare(other.Modified)
}

// Equal reports whether two Provider values are field-for-field identical.
func (p *Provider) Equal(other *Provider) bool {
	if p == nil || other == nil {
		return p == other
	}
	return p.BaseModel.Equal(other.BaseModel) &&
		p.Name == other.Name &&
		p.Slug == other.Slug &&
		p.Link == other.Link &&
		p.Description == other.Description &&
		p.ProviderType == other.ProviderType &&
		p.Endpoint == other.Endpoint &&
		p.APIType == other.APIType &&
		p.CatalogURL == other.CatalogURL &&
		p.ImagesURL == other.ImagesURL &&
		p.CatalogCached.Equal(other.CatalogCached) &&
		p.Extra.Equal(other.Extra) &&
		p.Status == other.Status &&
		p.IsDefault == other.IsDefault &&
		CompareNullULID(p.UsageID, other.UsageID) == 0
}

//============================================================================
// Resource and Identifiers
//============================================================================

func (p *Provider) Resource() resource.Resource {
	return resource.Provider
}

func (p *Provider) Identifiers() []sql.NamedArg {
	if !p.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: p.ID},
		}
	}
	if p.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: p.Slug},
		}
	}

	// Store should return an error if no identifier is provided.
	return nil
}

func (p *Provider) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		p.ID = id
	case string:
		p.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}
