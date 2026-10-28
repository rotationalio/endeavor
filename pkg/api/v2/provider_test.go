package api_test

// Unit tests for APIv2 provider types.

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

//=============================================================================
// Provider Validation
//=============================================================================

// TestProviderValidate verifies provider create and update validation rules.
func TestProviderValidate(t *testing.T) {
	t.Run("validate calls dto read only checks", func(t *testing.T) {
		p := &api.Provider{
			DTO:        api.DTO{ID: ulid.Make(), Created: time.Now(), Modified: time.Now()},
			Name:       "OpenAI",
			Endpoint:   "https://api.openai.com",
			CatalogURL: "https://example.com/catalog",
			Usage:      &api.Usage{},
		}
		err := p.Validate(http.MethodPost)
		validation.RequireValidationFields(t, err, "id", "created", "modified", "usage")
	})

	t.Run("create requires core fields", func(t *testing.T) {
		err := (&api.Provider{}).Validate(http.MethodPost)
		validation.RequireValidationFields(t, err, "name", "endpoint", "catalog_url")
	})

	t.Run("update requires core fields only", func(t *testing.T) {
		p := &api.Provider{
			Endpoint: "https://api.openai.com",
		}
		validation.RequireValidationFields(t, p.Validate(http.MethodPut), "name", "catalog_url")
	})

}

// Enforces the application-owned cardinality policy without extending Horizon's
// provider enum, and keeps mock provider types out of create/update payloads.
func TestProviderTypeInstanceLimits(t *testing.T) {
	for _, test := range []struct {
		typ    provider.ProviderType
		single bool
	}{
		{provider.ProviderTypeOpenAI, true},
		{provider.ProviderTypeOpenRouter, true},
		{provider.ProviderTypeOpenAICompatible, false},
		{provider.ProviderTypeMock, false},
	} {
		t.Run(test.typ.String(), func(t *testing.T) {
			row := models.Provider{ProviderType: test.typ}
			require.Equal(t, test.single, row.IsSingleInstance())
			p := api.Provider{Name: "Provider", Endpoint: "https://example.com/v1", CatalogURL: "https://example.com/v1/models", ProviderType: test.typ}
			patch := api.ProviderPatch{ProviderType: &test.typ}
			if test.typ == provider.ProviderTypeMock {
				validation.RequireValidationFields(t, p.Validate(http.MethodPost), "provider_type")
				validation.RequireValidationFields(t, patch.Validate(), "provider_type")
			} else {
				require.NoError(t, p.Validate(http.MethodPost))
				require.NoError(t, patch.Validate())
			}
		})
	}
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
		ProviderType:  provider.ProviderTypeOpenAI,
		Endpoint:      "https://api.openai.com",
		APIType:       provider.APITypeOpenAIChatCompletions,
		CatalogURL:    "https://example.com/catalog",
		CatalogCached: fields.Time(cached),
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
				AuthType:  auth.TypeAPIKey,
				Status:    provider.StatusConnected,
				LastUsed:  time.Now(),
				Created:   time.Now(),
				Modified:  time.Now(),
				IsDefault: true,
			},
			Credentials: credentials.APIKey("secret"),
		}
		validation.RequireValidationFields(t, form.Validate(http.MethodPost), "auth_type", "last_used", "created", "modified", "status")
	})

	t.Run("requires credentials and defaults empty name", func(t *testing.T) {
		form := &api.ProviderCredentialCreateForm{}
		validation.RequireValidationFields(t, form.Validate(http.MethodPost), "credentials")

		form = &api.ProviderCredentialCreateForm{Credentials: credentials.APIKey("secret")}
		require.NoError(t, form.Validate(http.MethodPost))
		require.Equal(t, "Provider Credential", form.Name)
	})

	t.Run("preserves credential field errors", func(t *testing.T) {
		form := &api.ProviderCredentialCreateForm{Credentials: credentials.Basic("", "")}
		validation.RequireValidationFields(t, form.Validate(http.MethodPost), "credentials.username", "credentials.password")

		form.Credentials = credentials.OpenAIOrganization("", "org", "project")
		validation.RequireValidationFields(t, form.Validate(http.MethodPost), "credentials.api_key")

		form.Credentials = &credentials.Credentials{}
		validation.RequireValidationFields(t, form.Validate(http.MethodPost), "credentials.type")
	})

	t.Run("accepts explicit no auth", func(t *testing.T) {
		form := &api.ProviderCredentialCreateForm{Credentials: credentials.None()}
		require.NoError(t, form.Validate(http.MethodPost))
	})

	t.Run("update requires at least one mutable field", func(t *testing.T) {
		update := &api.ProviderCredentialUpdate{}
		validation.RequireValidationFields(t, update.Validate(http.MethodPut), "name", "is_default")

		update = &api.ProviderCredentialUpdate{Name: "Renamed"}
		require.NoError(t, update.Validate(http.MethodPut))

		update = &api.ProviderCredentialUpdate{IsDefault: true}
		require.NoError(t, update.Validate(http.MethodPut))
	})

	t.Run("patch requires at least one mutable field", func(t *testing.T) {
		patch := &api.ProviderCredentialPatch{}
		validation.RequireValidationFields(t, patch.Validate(http.MethodPatch), "provider_credential")

		makeDefault := true
		patch = &api.ProviderCredentialPatch{IsDefault: &makeDefault}
		require.NoError(t, patch.Validate(http.MethodPatch))
	})

	t.Run("patch rejects blank name", func(t *testing.T) {
		blank := "   "
		patch := &api.ProviderCredentialPatch{Name: &blank}
		validation.RequireValidationFields(t, patch.Validate(http.MethodPatch), "name")
	})

	t.Run("patch rejects clearing default", func(t *testing.T) {
		clearDefault := false
		patch := &api.ProviderCredentialPatch{IsDefault: &clearDefault}
		validation.RequireValidationFields(t, patch.Validate(http.MethodPatch), "is_default")
	})
}

func TestProviderPatchMerge(t *testing.T) {
	current := &models.Provider{
		Name:       "OpenAI",
		Endpoint:   "https://api.openai.com",
		CatalogURL: "https://example.com/catalog",
	}
	newName := "Renamed"
	patch := &api.ProviderPatch{Name: &newName}
	patch.Merge(current)
	require.Equal(t, "Renamed", current.Name)
	require.Equal(t, "https://api.openai.com", current.Endpoint)
}

func TestProviderPatchRejectsClearingDefault(t *testing.T) {
	clearDefault := false
	patch := &api.ProviderPatch{IsDefault: &clearDefault}
	validation.RequireValidationFields(t, patch.Validate(), "is_default")
}

func TestProviderCredentialPatchMerge(t *testing.T) {
	current := &models.ProviderCredential{Name: "Primary", IsDefault: false}
	newName := "Renamed"
	patch := &api.ProviderCredentialPatch{Name: &newName}
	patch.Merge(current)
	require.Equal(t, "Renamed", current.Name)
	require.False(t, current.IsDefault)

	blank := "   "
	patch = &api.ProviderCredentialPatch{Name: &blank}
	patch.Merge(current)
	require.Equal(t, "Renamed", current.Name)
}

func TestProviderCredentialUpdateApply(t *testing.T) {
	current := &models.ProviderCredential{Name: "Primary", IsDefault: false}
	update := &api.ProviderCredentialUpdate{IsDefault: true}
	update.Apply(current)
	require.Equal(t, "Primary", current.Name)
	require.True(t, current.IsDefault)

	update = &api.ProviderCredentialUpdate{Name: "Renamed"}
	update.Apply(current)
	require.Equal(t, "Renamed", current.Name)
	require.False(t, current.IsDefault)
}

// TestProviderCredentialConversions verifies store-to-API conversion and back for provider credential fields.
func TestProviderCredentialConversions(t *testing.T) {
	row := &models.ProviderCredential{
		ProviderID: ulid.Make(),
		SecretID:   ulid.Make(),
		Name:       "Primary",
		AuthType:   auth.TypeAPIKey,
		IsDefault:  true,
		SelfHosted: true,
		Status:     provider.StatusConnected,
		Created:    fields.TimeNow(),
		Modified:   fields.TimeNow(),
	}

	out := api.NewProviderCredential(row)
	require.Equal(t, row.Name, out.Name)
	require.Equal(t, row.AuthType, out.AuthType)
	require.Equal(t, row.SelfHosted, out.SelfHosted)
	require.Equal(t, row.Status, out.Status)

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
		Credentials: credentials.APIKey("secret"),
	}
	model := form.Model(row.ProviderID, row.SecretID)
	require.Equal(t, row.ProviderID, model.ProviderID)
	require.Equal(t, row.SecretID, model.SecretID)
	require.Equal(t, auth.TypeAPIKey, model.AuthType)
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

//=============================================================================
// Provider Status Response
//=============================================================================

// TestNewProviderStatusResponse verifies success and failure shapes for the
// shared provider connectivity and catalog refresh API response.
func TestNewProviderStatusResponse(t *testing.T) {
	t.Parallel()

	ok := api.NewProviderStatusResponse(provider.StatusConnected, nil)
	require.True(t, ok.Success)
	require.Equal(t, provider.StatusConnected, ok.Status)
	require.Empty(t, ok.Error)

	fail := api.NewProviderStatusResponse(provider.StatusAuthRequired, errors.New("401 Unauthorized"))
	require.False(t, fail.Success)
	require.Equal(t, provider.StatusAuthRequired, fail.Status)
	require.NotEmpty(t, fail.Error)
}
