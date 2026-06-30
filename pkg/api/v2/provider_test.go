package api_test

// Unit tests for APIv2 provider types.

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors/errtest"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider Validation
//=============================================================================

// TestProviderValidate verifies provider create and update validation rules.
func TestProviderValidate(t *testing.T) {
	t.Run("create rejects read only fields", func(t *testing.T) {
		p := &api.ProviderCreate{
			Provider: api.Provider{
				ID:         ulid.Make(),
				Name:       "OpenAI",
				Endpoint:   "https://api.openai.com",
				CatalogURL: "https://example.com/catalog",
				Created:    time.Now(),
				Modified:   time.Now(),
				UsageID:    ulid.Make(),
			},
			Credentials: &client.Credentials{
				Type:   client.AuthTypeAPIKey,
				APIKey: "secret",
			},
		}
		err := p.Validate(true)
		errtest.RequireValidationFields(t, err, "id", "created", "modified", "usage_id")
	})

	t.Run("create requires core fields", func(t *testing.T) {
		err := (&api.ProviderCreate{}).Validate(true)
		errtest.RequireValidationFields(t, err, "name", "endpoint", "catalog_url")
	})

	t.Run("update requires id", func(t *testing.T) {
		p := &api.Provider{
			Name:       "OpenAI",
			Endpoint:   "https://api.openai.com",
			CatalogURL: "https://example.com/catalog",
		}
		errtest.RequireValidationFields(t, p.Validate(false), "id")
	})

}

//=============================================================================
// Provider Conversions
//=============================================================================

// TestProviderModelRoundTrip verifies store-to-API conversion and back for core provider fields.
func TestProviderModelRoundTrip(t *testing.T) {
	cached := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store := &models.Provider{
		Name:          "OpenAI",
		Slug:          "openai",
		Link:          sql.NullString{String: "https://openai.com", Valid: true},
		Description:   sql.NullString{String: "Provider", Valid: true},
		ProviderType:  client.ProviderTypeOpenAI,
		Endpoint:      "https://api.openai.com",
		APIType:       client.APITypeOpenAIChatCompletions,
		CatalogURL:    "https://example.com/catalog",
		CatalogCached: fields.Time(cached),
		AuthType:      client.AuthTypeAPIKey,
	}
	store.ID = ulid.Make()
	store.Created = fields.TimeNow()
	store.Modified = store.Created

	out := api.NewProvider(store)
	require.Equal(t, store.ID, out.ID)
	require.Equal(t, cached, out.CatalogCached)

	back, err := out.Model()
	require.NoError(t, err)
	require.True(t, store.Equal(back))
}

// TestProviderModelRoundTripNullableFields verifies optional provider fields round-trip correctly.
func TestProviderModelRoundTripNullableFields(t *testing.T) {
	t.Run("Extra", func(t *testing.T) {
		create := &api.ProviderCreate{
			Provider: api.Provider{
				Name:       "OpenAI",
				Endpoint:   "https://api.openai.com",
				CatalogURL: "https://example.com/catalog",
				Extra:      []byte(`{"region":"us"}`),
			},
			Credentials: &client.Credentials{
				Type:   client.AuthTypeAPIKey,
				APIKey: "secret",
			},
		}

		// Credentials are intentionally present in input but should not be persisted.
		require.Equal(t, "secret", create.Credentials.APIKey)

		back, err := create.Model()
		require.NoError(t, err)
		require.True(t, back.Extra.Valid)
		require.JSONEq(t, `{"region":"us"}`, string(back.Extra.JSONB))
		require.False(t, back.Credentials.Valid)
	})

	t.Run("ResponseOmitsCredentialReference", func(t *testing.T) {
		store := &models.Provider{
			Name:       "Bare",
			Endpoint:   "https://api.example.com",
			CatalogURL: "https://example.com/catalog",
			Credentials: ulid.NullULID{
				ULID:  ulid.Make(),
				Valid: true,
			},
		}
		store.ID = ulid.Make()

		out := api.NewProvider(store)
		require.Empty(t, out.Link)
		require.True(t, out.CatalogCached.IsZero())
	})
}

//=============================================================================
// Provider List Wrappers
//=============================================================================

// TestProviderListWrapper verifies paginated provider list response construction.
func TestProviderListWrapper(t *testing.T) {
	query := &paging.PageQuery{PageSize: 1, Offset: 1}
	list := api.NewProviderList([]*models.Provider{
		{Name: "A"},
	}, query)

	require.NotNil(t, list.Page)
	require.Equal(t, 1, list.Page.PageSize)
	require.Equal(t, 1, list.Page.Offset)
	require.Len(t, list.Providers, 1)
}
