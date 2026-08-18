package models_test

import (
	"database/sql"
	"strings"
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Database Conformance Tests
//=============================================================================

// TestProviderCRUDConformance verifies Provider satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestProviderCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Provider]{
		Table:  "providers",
		Create: suite.NewProvider,
		Update: suite.UpdateProvider,
	})
}

//=============================================================================
// Unit Tests
//=============================================================================

func TestProvider_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		provider := &Provider{Name: "OpenAI"}
		provider.Prepare(tidal.Create)

		suite.AssertBaseModelPrepared(t, &provider.BaseModel, tidal.Create)
		require.Equal(t, "openai", provider.Slug)
	})

	t.Run("Update", func(t *testing.T) {
		provider := &Provider{BaseModel: suite.MockBase, Name: "OpenAI"}
		provider.Prepare(tidal.Update)

		suite.AssertBaseModelPrepared(t, &provider.BaseModel, tidal.Update)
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
				ImagesURL:  "https://api.openai.com/images",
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
				ImagesURL:  "https://api.openai.com/images",
			},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name: "missing catalog url",
			provider: &Provider{
				Name:      "OpenAI",
				Slug:      "openai",
				Endpoint:  "https://api.openai.com",
				ImagesURL: "https://api.openai.com/images",
			},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name: "missing images url",
			provider: &Provider{
				Name:       "OpenAI",
				Slug:       "openai",
				Endpoint:   "https://api.openai.com",
				CatalogURL: "https://api.openai.com/models",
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
				ImagesURL:  "https://api.openai.com/images",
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
				ImagesURL:  "https://api.openai.com/images",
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
				ImagesURL:  "https://api.openai.com/images",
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
