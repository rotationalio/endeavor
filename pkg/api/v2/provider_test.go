package api_test

// Unit tests for APIv2 provider types.

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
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
		p := &api.Provider{
			ID:         ulid.Make(),
			Name:       "OpenAI",
			Endpoint:   "https://api.openai.com",
			CatalogURL: "https://example.com/catalog",
			Created:    time.Now(),
			Modified:   time.Now(),
			UsageID:    ulid.Make(),
			Status:     enum.ClientStatusConnected,
		}
		err := p.Validate(true)
		errtest.RequireValidationFields(t, err, "id", "created", "modified", "usage_id", "status")
	})

	t.Run("create requires core fields", func(t *testing.T) {
		err := (&api.Provider{}).Validate(true)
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
		Status:        enum.ClientStatusConnected,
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
		create := &api.Provider{
			Name:       "OpenAI",
			Endpoint:   "https://api.openai.com",
			CatalogURL: "https://example.com/catalog",
			Extra:      []byte(`{"region":"us"}`),
		}

		back, err := create.Model()
		require.NoError(t, err)
		require.True(t, back.Extra.Valid)
		require.JSONEq(t, `{"region":"us"}`, string(back.Extra.JSONB))
	})
}

//=============================================================================
// Provider Credential Validation and Conversion
//=============================================================================

// TestProviderCredentialFormValidate verifies provider credential create and update validation rules.
func TestProviderCredentialFormValidate(t *testing.T) {
	t.Run("rejects read only fields", func(t *testing.T) {
		form := &api.ProviderCredentialCreateForm{
			ProviderCredential: api.ProviderCredential{
				Name:      "Primary",
				AuthType:  client.AuthTypeAPIKey,
				LastUsed:  time.Now(),
				Created:   time.Now(),
				Modified:  time.Now(),
				IsDefault: true,
			},
			Credentials: &client.Credentials{
				Type:   client.AuthTypeAPIKey,
				APIKey: "secret",
			},
		}
		errtest.RequireValidationFields(t, form.Validate(), "auth_type", "last_used", "created", "modified")
	})

	t.Run("requires name and credentials", func(t *testing.T) {
		form := &api.ProviderCredentialCreateForm{}
		errtest.RequireValidationFields(t, form.Validate(), "name", "credentials")
	})

	t.Run("update requires at least one mutable field", func(t *testing.T) {
		form := &api.ProviderCredentialUpdateForm{}
		require.Error(t, form.Validate())

		form = &api.ProviderCredentialUpdateForm{Name: "Renamed"}
		require.NoError(t, form.Validate())

		makeDefault := true
		form = &api.ProviderCredentialUpdateForm{IsDefault: &makeDefault}
		require.NoError(t, form.Validate())
	})
}

// TestProviderCredentialConversions verifies store-to-API conversion and back for provider credential fields.
func TestProviderCredentialConversions(t *testing.T) {
	row := &models.ProviderCredential{
		ProviderID: ulid.Make(),
		SecretID:   ulid.Make(),
		Name:       "Primary",
		AuthType:   client.AuthTypeAPIKey,
		IsDefault:  true,
		SelfHosted: true,
		Created:    fields.TimeNow(),
		Modified:   fields.TimeNow(),
	}

	out := api.NewProviderCredential(row)
	require.Equal(t, row.Name, out.Name)
	require.Equal(t, row.AuthType, out.AuthType)
	require.Equal(t, row.SelfHosted, out.SelfHosted)

	list := api.NewProviderCredentialList([]*models.ProviderCredential{row}, &paging.PageQuery{PageSize: 1, Offset: 0})
	require.NotNil(t, list.Page)
	require.Equal(t, row.ProviderID, list.ProviderID)
	require.Len(t, list.Credentials, 1)

	form := &api.ProviderCredentialCreateForm{
		ProviderCredential: api.ProviderCredential{
			Name:       "Primary",
			IsDefault:  true,
			SelfHosted: true,
		},
		Credentials: &client.Credentials{
			Type:   client.AuthTypeAPIKey,
			APIKey: "secret",
		},
	}
	model := form.Model(row.ProviderID, row.SecretID)
	require.Equal(t, row.ProviderID, model.ProviderID)
	require.Equal(t, row.SecretID, model.SecretID)
	require.Equal(t, client.AuthTypeAPIKey, model.AuthType)
	require.True(t, model.SelfHosted)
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

// TestProviderTypeList verifies provider-type form metadata is correct. When
// adding new providers, add them to the test cases.
func TestProviderTypeList(t *testing.T) {
	list := api.NewProviderTypeList()
	require.Len(t, list.Labels, 3)
	require.Len(t, list.Providers, 3)

	t.Run("returns built-in provider templates", func(t *testing.T) {
		require.Equal(t, "OpenRouter", list.Labels[0])
		require.Equal(t, client.ProviderTypeOpenRouter, list.Providers[0].ProviderType)
		require.NotNil(t, list.Providers[0].Credential)
		require.Equal(t, client.AuthTypeAPIKey, list.Providers[0].Credential.Credentials.Type)
		require.True(t, list.Providers[0].Credential.IsDefault)

		require.Equal(t, "OpenAI", list.Labels[1])
		require.Equal(t, client.ProviderTypeOpenAI, list.Providers[1].ProviderType)
		require.NotNil(t, list.Providers[1].Credential)
		require.Equal(t, client.AuthTypeAPIKey, list.Providers[1].Credential.Credentials.Type)
		require.True(t, list.Providers[1].Credential.IsDefault)
	})

	t.Run("returns custom provider template with default API key auth", func(t *testing.T) {
		require.Equal(t, "Custom Provider", list.Labels[2])
		require.Equal(t, api.Provider{}, (*list.Providers[2]).Provider)
		require.Equal(t, client.AuthTypeAPIKey, (*list.Providers[2]).Credential.Credentials.Type)
		require.True(t, (*list.Providers[2]).Credential.IsDefault)
		require.Equal(t, "Default", (*list.Providers[2]).Credential.Name)
	})
}
