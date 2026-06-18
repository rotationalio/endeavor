package models_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Database Conformance Tests
//=============================================================================

// TestProviderCRUDConformance verifies Provider satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestProviderCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Provider]{
		Table: "providers",
		Create: func() *Provider {
			suffix := ulid.MakeSecure().String()
			return &Provider{
				Name:       fmt.Sprintf("Conformance Provider %s", suffix),
				Endpoint:   "https://example.com/api",
				CatalogURL: "https://example.com/catalog",
			}
		},
		Update: func(p *Provider) {
			p.Name = "Updated Conformance Provider"
			p.Link = sql.NullString{Valid: true, String: "https://example.com/docs"}
		},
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

func TestProvider_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		testCases := []struct {
			provider  *Provider
			operation tidal.Operation
		}{
			{
				provider: &Provider{
					Name:       "OpenAI",
					Endpoint:   "https://api.openai.com",
					CatalogURL: "https://api.openai.com/models",
				},
				operation: tidal.Create,
			},
			{
				provider: &Provider{
					Name:       "OpenAI",
					Slug:       "openai",
					Endpoint:   "https://api.openai.com",
					CatalogURL: "https://api.openai.com/models",
				},
				operation: tidal.Create,
			},
			{
				provider: &Provider{
					BaseModel:  mvBase,
					Name:       "OpenAI",
					Endpoint:   "https://api.openai.com",
					CatalogURL: "https://api.openai.com/models",
				},
				operation: tidal.Update,
			},
		}

		for i, tc := range testCases {
			tc.provider.Prepare(tc.operation)
			err := tc.provider.Validate(tc.operation)
			require.NoError(t, err, "test case %d", i)
		}
	})

	t.Run("Invalid", func(t *testing.T) {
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
	})
}
