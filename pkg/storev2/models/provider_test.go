package models_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Database Conformance Tests
//=============================================================================

// TestProviderCRUDConformance verifies Provider satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestProviderCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Provider]{
		Table:  "providers",
		Create: createConformanceProvider,
		Update: updateConformanceProvider,
	})
}

//=============================================================================
// Unit Tests
//=============================================================================

func TestProvider_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		provider := &Provider{Name: "OpenAI"}
		provider.Prepare(tidal.Create)

		assertBaseModelPrepared(t, &provider.BaseModel, tidal.Create)
		require.Equal(t, "openai", provider.Slug)
	})

	t.Run("Update", func(t *testing.T) {
		provider := &Provider{BaseModel: mvBase, Name: "OpenAI"}
		provider.Prepare(tidal.Update)

		assertBaseModelPrepared(t, &provider.BaseModel, tidal.Update)
		require.Equal(t, "openai", provider.Slug)
	})
}

func TestProvider_ValidateInvalid(t *testing.T) {
	testCases := []struct {
		name      string
		provider  *Provider
		operation tidal.Operation
		err       error
	}{
		{
			name: "missing name",
			provider: &Provider{
				Slug:       "openai",
				Endpoint:   "https://api.openai.com",
				CatalogURL: "https://api.openai.com/models",
			},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name: "missing endpoint",
			provider: &Provider{
				Name:       "OpenAI",
				Slug:       "openai",
				CatalogURL: "https://api.openai.com/models",
			},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name: "missing catalog url",
			provider: &Provider{
				Name:     "OpenAI",
				Slug:     "openai",
				Endpoint: "https://api.openai.com",
			},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name: "name too long",
			provider: &Provider{
				Name:       strings.Repeat("a", 257),
				Endpoint:   "https://api.openai.com",
				CatalogURL: "https://api.openai.com/models",
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
		{
			name: "endpoint too long",
			provider: &Provider{
				Name:       "OpenAI",
				Endpoint:   "https://example.com/" + strings.Repeat("a", 2000),
				CatalogURL: "https://api.openai.com/models",
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
		{
			name: "link too long",
			provider: &Provider{
				Name:       "OpenAI",
				Endpoint:   "https://api.openai.com",
				CatalogURL: "https://api.openai.com/models",
				Link:       sql.NullString{Valid: true, String: strings.Repeat("a", 2001)},
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.provider.Prepare(tc.operation)
			err := tc.provider.Validate(tc.operation)
			require.ErrorIs(t, err, tc.err)
		})
	}
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceProvider() *Provider {
	suffix := ulid.MakeSecure().String()
	cached := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return &Provider{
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

func updateConformanceProvider(p *Provider) {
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
