package suite

import (
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store/models"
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
		ProviderType:  types.ProviderTypeOpenAI,
		Endpoint:      "https://example.com/api",
		APIType:       types.APITypeOpenAIChatCompletions,
		CatalogURL:    "https://example.com/catalog",
		ImagesURL:     "https://example.com/images",
		CatalogCached: fields.Time(cached),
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
	p.ProviderType = types.ProviderTypeOpenRouter
	p.Endpoint = "https://example.com/api/v2"
	p.APIType = types.APITypeOpenAIResponses
	p.CatalogURL = "https://example.com/catalog/v2"
	p.ImagesURL = "https://example.com/images/v2"
	p.CatalogCached = fields.Time(cached)
	p.Extra = fields.NullJSONB{JSONB: fields.JSONB(`{"region":"eu"}`), Valid: true}
	p.UsageID = ulid.NullULID{}
}
