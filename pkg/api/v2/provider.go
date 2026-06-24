package api

// Provider API types and conversions for storev2 providers.

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	models "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider Types
//=============================================================================

// Provider is the API representation of a storev2 provider.
type Provider struct {
	ID            ulid.ULID           `json:"id,omitempty"`
	Name          string              `json:"name"`
	Slug          string              `json:"slug,omitempty"`
	Link          string              `json:"link,omitempty"`
	Description   string              `json:"description,omitempty"`
	ProviderType  client.ProviderType `json:"provider_type,omitempty"`
	Endpoint      string              `json:"endpoint"`
	APIType       client.APIType      `json:"api_type,omitempty"`
	CatalogURL    string              `json:"catalog_url"`
	CatalogCached *time.Time          `json:"catalog_cached,omitempty"`
	AuthType      client.AuthType     `json:"auth_type,omitempty"`
	Credentials   ulid.ULID           `json:"credentials,omitempty"`
	Extra         json.RawMessage     `json:"extra,omitempty"`
	UsageID       ulid.ULID           `json:"usage_id,omitempty"`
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

//=============================================================================
// Provider Constructors
//=============================================================================

// NewProvider converts a store provider into an API provider.
func NewProvider(p *models.Provider) *Provider {
	if p == nil {
		return nil
	}

	out := &Provider{
		ID:           p.ID,
		Name:         p.Name,
		Slug:         p.Slug,
		Endpoint:     p.Endpoint,
		ProviderType: p.ProviderType,
		APIType:      p.APIType,
		CatalogURL:   p.CatalogURL,
		AuthType:     p.AuthType,
		Created:      p.Created,
		Modified:     p.Modified,
	}

	if p.Link.Valid {
		out.Link = p.Link.String
	}
	if p.Description.Valid {
		out.Description = p.Description.String
	}
	if p.CatalogCached.Valid {
		t := p.CatalogCached.Time
		out.CatalogCached = &t
	}
	if p.Credentials.Valid {
		out.Credentials = p.Credentials.ULID
	}
	if p.Extra.Valid {
		out.Extra = json.RawMessage(p.Extra.JSONB)
	}
	if p.UsageID.Valid {
		out.UsageID = p.UsageID.ULID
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

//=============================================================================
// Provider Conversions
//=============================================================================

// Model converts the API provider into a store provider.
func (p *Provider) Model() (*models.Provider, error) {
	if p == nil {
		return nil, nil
	}

	out := &models.Provider{
		Name:         strings.TrimSpace(p.Name),
		Slug:         strings.TrimSpace(p.Slug),
		ProviderType: p.ProviderType,
		Endpoint:     strings.TrimSpace(p.Endpoint),
		APIType:      p.APIType,
		CatalogURL:   strings.TrimSpace(p.CatalogURL),
		AuthType:     p.AuthType,
	}
	out.ID = p.ID
	out.Created = p.Created
	out.Modified = p.Modified

	if link := strings.TrimSpace(p.Link); link != "" {
		out.Link = sql.NullString{String: link, Valid: true}
	}
	if desc := strings.TrimSpace(p.Description); desc != "" {
		out.Description = sql.NullString{String: desc, Valid: true}
	}
	if p.CatalogCached != nil {
		out.CatalogCached = sql.NullTime{Time: *p.CatalogCached, Valid: true}
	}
	if !p.Credentials.IsZero() {
		out.Credentials = ulid.NullULID{ULID: p.Credentials, Valid: true}
	}
	if len(p.Extra) > 0 {
		out.Extra = fields.NullJSONB{JSONB: fields.JSONB(p.Extra), Valid: true}
	}
	if !p.UsageID.IsZero() {
		out.UsageID = ulid.NullULID{ULID: p.UsageID, Valid: true}
	}

	return out, nil
}

//=============================================================================
// Provider Validation
//=============================================================================

// Validate checks provider payload constraints for create or update requests.
func (p *Provider) Validate(create bool) (err error) {
	if create && !p.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}
	if !create && p.ID.IsZero() {
		err = ValidationError(err, MissingField("id"))
	}
	if !p.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}
	if !p.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}
	if !p.UsageID.IsZero() {
		err = ValidationError(err, ReadOnlyField("usage_id"))
	}

	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	p.Endpoint = strings.TrimSpace(p.Endpoint)
	if p.Endpoint == "" {
		err = ValidationError(err, MissingField("endpoint"))
	}

	p.CatalogURL = strings.TrimSpace(p.CatalogURL)
	if p.CatalogURL == "" {
		err = ValidationError(err, MissingField("catalog_url"))
	}

	return err
}
