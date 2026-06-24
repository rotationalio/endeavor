package suite

import (
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewProvider returns a provider row for conformance tests.
func NewProvider() *models.Provider {
	suffix := ulid.MakeSecure().String()
	cached := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return &models.Provider{
		Name:          fmt.Sprintf("Conformance Provider %s", suffix),
		Link:          sql.NullString{Valid: true, String: "https://example.com"},
		Description:   sql.NullString{Valid: true, String: "Conformance provider description"},
		ProviderType:  client.ProviderTypeOpenAI,
		Endpoint:      "https://example.com/api",
		APIType:       client.APITypeOpenAIChatCompletions,
		CatalogURL:    "https://example.com/catalog",
		CatalogCached: sql.NullTime{Valid: true, Time: cached},
		AuthType:      client.AuthTypeAPIKey,
		Extra:         fields.NullJSONB{JSONB: fields.JSONB(`{"region":"us"}`), Valid: true},
		UsageID:       ulid.NullULID{},
	}
}

// UpdateProvider mutates a provider row for update roundtrip tests.
func UpdateProvider(p *models.Provider) {
	cached := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	p.Name = "Updated Conformance Provider"
	p.Slug = "updated-conformance-provider"
	p.Link = sql.NullString{Valid: true, String: "https://example.com/docs"}
	p.Description = sql.NullString{Valid: true, String: "Updated provider description"}
	p.ProviderType = client.ProviderTypeOpenRouter
	p.Endpoint = "https://example.com/api/v2"
	p.APIType = client.APITypeOpenAIResponses
	p.CatalogURL = "https://example.com/catalog/v2"
	p.CatalogCached = sql.NullTime{Valid: true, Time: cached}
	p.AuthType = client.AuthTypeToken
	p.Credentials = ulid.NullULID{}
	p.Extra = fields.NullJSONB{JSONB: fields.JSONB(`{"region":"eu"}`), Valid: true}
	p.UsageID = ulid.NullULID{}
}

// EqualProvider compares two provider rows for equality.
func EqualProvider(a, b *models.Provider) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Slug == b.Slug &&
		a.Link == b.Link &&
		a.Description == b.Description &&
		a.ProviderType == b.ProviderType &&
		a.Endpoint == b.Endpoint &&
		a.APIType == b.APIType &&
		a.CatalogURL == b.CatalogURL &&
		EqualNullTime(a.CatalogCached, b.CatalogCached) &&
		a.AuthType == b.AuthType &&
		EqualNullULID(a.Credentials, b.Credentials) &&
		EqualNullJSONB(a.Extra, b.Extra) &&
		EqualNullULID(a.UsageID, b.UsageID) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
