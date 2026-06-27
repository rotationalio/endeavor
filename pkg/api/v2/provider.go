package api

// Provider API types and conversions for storev2 providers.

import (
	"encoding/json"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider
//=============================================================================

// --- Model Types ---

// Provider is the API representation of a storev2 provider.
type Provider struct {
	ID            ulid.ULID           `json:"id,omitzero"`
	Name          string              `json:"name"`
	Slug          string              `json:"slug,omitzero"`
	Link          string              `json:"link,omitzero"`
	Description   string              `json:"description,omitzero"`
	ProviderType  client.ProviderType `json:"provider_type,omitzero"`
	Endpoint      string              `json:"endpoint"`
	APIType       client.APIType      `json:"api_type,omitzero"`
	CatalogURL    string              `json:"catalog_url"`
	CatalogCached time.Time           `json:"catalog_cached,omitzero"`
	AuthType      client.AuthType     `json:"auth_type,omitzero"`
	Extra         json.RawMessage     `json:"extra,omitempty"`
	UsageID       ulid.ULID           `json:"usage_id,omitzero"`
	Created       time.Time           `json:"created"`
	Modified      time.Time           `json:"modified"`
}

// ProviderList is the paginated list response for providers.
type ProviderList struct {
	Page      *paging.Page `json:"page"`
	Providers []*Provider  `json:"providers"`
}

// ProviderListQuery binds list query parameters for providers.
type ProviderListQuery struct {
	paging.PageQuery
}

// --- Provider Constructors ---

// NewProvider converts a store provider into an API provider.
func NewProvider(p *models.Provider) *Provider {
	if p == nil {
		return nil
	}

	out := &Provider{
		ID:            p.ID,
		Name:          p.Name,
		Slug:          p.Slug,
		Link:          stringValue(p.Link),
		Description:   stringValue(p.Description),
		ProviderType:  p.ProviderType,
		Endpoint:      p.Endpoint,
		APIType:       p.APIType,
		CatalogURL:    p.CatalogURL,
		CatalogCached: p.CatalogCached.Time(),
		AuthType:      p.AuthType,
		Extra:         jsonValue(p.Extra),
		UsageID:       ulidValue(p.UsageID),
		Created:       p.Created.Time(),
		Modified:      p.Modified.Time(),
	}

	return out
}

// NewProviderList builds a paginated provider list response.
func NewProviderList(providers []*models.Provider, query *paging.PageQuery) *ProviderList {
	out := &ProviderList{
		Page:      paging.NewPage(query),
		Providers: make([]*Provider, 0, len(providers)),
	}

	for _, p := range providers {
		if p == nil {
			continue
		}
		out.Providers = append(out.Providers, NewProvider(p))
	}

	return out
}

// --- Provider Methods ---

// Normalize trims user-controlled string fields before validation or conversion.
func (p *Provider) Normalize() {
	if p == nil {
		return
	}

	p.Name = strings.TrimSpace(p.Name)
	p.Slug = strings.TrimSpace(p.Slug)
	p.Link = strings.TrimSpace(p.Link)
	p.Description = strings.TrimSpace(p.Description)
	p.Endpoint = strings.TrimSpace(p.Endpoint)
	p.CatalogURL = strings.TrimSpace(p.CatalogURL)
}

// Model converts the API provider payload into a store provider.
func (p *Provider) Model() (*models.Provider, error) {
	if p == nil {
		return nil, nil
	}

	p.Normalize()

	out := &models.Provider{
		BaseModel:     tidal.BaseModel{ID: p.ID, Created: fields.Time(p.Created), Modified: fields.Time(p.Modified)},
		Name:          p.Name,
		Slug:          p.Slug,
		Link:          nullString(p.Link),
		Description:   nullString(p.Description),
		ProviderType:  p.ProviderType,
		Endpoint:      p.Endpoint,
		APIType:       p.APIType,
		CatalogURL:    p.CatalogURL,
		CatalogCached: fields.Time(p.CatalogCached),
		AuthType:      p.AuthType,
		Extra:         nullJSON(p.Extra),
		UsageID:       nullULID(p.UsageID),
	}

	return out, nil
}

// Validate checks provider payload constraints for create or update requests.
func (p *Provider) Validate(create bool) (err error) {
	p.Normalize()

	if create && !p.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if !create && p.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}
	if !p.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !p.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}
	if !p.UsageID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("usage_id"))
	}
	if p.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if p.Endpoint == "" {
		err = errors.ValidationError(err, errors.MissingField("endpoint"))
	}
	if p.CatalogURL == "" {
		err = errors.ValidationError(err, errors.MissingField("catalog_url"))
	}

	return err
}

//=============================================================================
// ProviderCreate
//=============================================================================

// ProviderCreate is the API payload for provider creation. It includes the
// provider core fields and an optional credentials field.
type ProviderCreate struct {
	Provider
	Credentials *client.Credentials `json:"credentials,omitempty"`
}

// Validate checks provider payload constraints for create requests.
func (p *ProviderCreate) Validate(create bool) (err error) {
	p.Normalize()

	err = p.Provider.Validate(create)

	if p.Credentials != nil {
		if verr := p.Credentials.ValidateFor("credentials"); verr != nil {
			if vlist, ok := verr.(errors.ValidationErrors); ok {
				err = errors.ValidationError(err, vlist.Prefix("credentials")...)
			} else {
				err = errors.ValidationError(err, errors.IncorrectField("credentials", verr.Error()))
			}
		}
	}

	return err
}
