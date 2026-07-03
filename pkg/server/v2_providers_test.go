package server_test

// Integration tests for APIv2 provider routes.

import (
	"context"
	"database/sql"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider Fixtures
//=============================================================================

var providerCreateOmit = []string{"id", "slug", "created", "modified", "usage_id", "catalog_cached"}

// sampleProviderPayload returns a unique POST /v2/providers body from storev2 suite fixtures.
func sampleProviderPayload() map[string]any {
	payload := mustCreatePayload(api.NewProvider(storesuite.NewProvider()), providerCreateOmit...)
	payload["credential"] = map[string]any{
		"name":       "Primary",
		"is_default": true,
		"credentials": map[string]any{
			"type":    "api_key",
			"api_key": "test-secret",
		},
	}
	return payload
}

// providerUpdatePayload returns a minimal valid provider PUT body.
func providerUpdatePayload(id ulid.ULID, name, endpoint, catalogURL string) map[string]any {
	return map[string]any{
		"id":          id.String(),
		"name":        name,
		"endpoint":    endpoint,
		"catalog_url": catalogURL,
	}
}

// createProviderViaAPI creates a provider through the test server and returns the decoded response.
func (s *v2APISuite) createProviderViaAPI() api.Provider {
	rec := s.Request(http.MethodPost, "/v2/providers", sampleProviderPayload())
	s.Equal(http.StatusCreated, rec.Code)
	var out api.Provider
	s.DecodeJSON(rec, &out)
	s.False(out.ID.IsZero())
	return out
}

//=============================================================================
// Provider CRUD
//=============================================================================

// TestV2ProvidersCRUD verifies create, retrieve, list, update, and delete for /v2/providers.
func (s *v2APISuite) TestV2ProvidersCRUD() {
	s.enableCoffer(context.Background())

	var created api.Provider
	s.Run("Create", func() {
		rec := s.Request(http.MethodPost, "/v2/providers", sampleProviderPayload())
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
		s.NotEmpty(created.Slug)
		s.False(created.Created.IsZero())
		s.False(created.Modified.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/providers/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
		var retrieved api.Provider
		s.DecodeJSON(rec, &retrieved)
		s.Equal(created.ID, retrieved.ID)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/providers", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.ProviderList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Len(list.Providers, 1)
	})

	s.Run("Update", func() {
		rec := s.Request(http.MethodPut, "/v2/providers/"+created.ID.String(), providerUpdatePayload(
			created.ID, "Updated Provider", created.Endpoint, created.CatalogURL,
		))
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/providers/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rec = s.Request(http.MethodGet, "/v2/providers/"+created.ID.String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "provider not found")
	})
}

// TestV2ProviderTypes verifies GET /v2/providers/types response.
func (s *v2APISuite) TestV2ProviderTypes() {
	rec := s.Request(http.MethodGet, "/v2/providers/types", nil)
	s.Equal(http.StatusOK, rec.Code)

	var out api.ProviderTypeList
	s.DecodeJSON(rec, &out)
	// This is a quick smoke test only used to ensure the route returns a valid
	// response; the full list structure is tested in TestProviderTypeList in
	// api/v2/provider_test.go.
	s.Require().Len(out.Labels, len(api.NewProviderTypeList().Labels))
	s.Require().Len(out.Providers, len(api.NewProviderTypeList().Providers))
}

//=============================================================================
// Provider Create
//=============================================================================

// TestV2ProvidersCreate verifies provider create semantics for read-only and opaque fields.
func (s *v2APISuite) TestV2ProvidersCreate() {
	s.enableCoffer(context.Background())

	s.Run("RejectsUsageID", func() {
		payload := sampleProviderPayload()
		payload["usage_id"] = ulid.Make().String()
		rec := s.Request(http.MethodPost, "/v2/providers", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "read-only field usage_id: this field cannot be written by the user")
	})
}

//=============================================================================
// Provider Errors
//=============================================================================

// TestV2ProvidersErrors verifies provider validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2ProvidersErrors() {
	s.enableCoffer(context.Background())

	s.Run("MalformedULID", func() {
		badPath := "/v2/providers/not-a-ulid"
		for _, tc := range []struct {
			name   string
			method string
			body   any
		}{
			{"GET", http.MethodGet, nil},
			{"PUT", http.MethodPut, map[string]any{"name": "x"}},
			{"DELETE", http.MethodDelete, nil},
		} {
			s.Run(tc.name, func() {
				rec := s.Request(tc.method, badPath, tc.body)
				s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
			})
		}

		rec := s.Request(http.MethodGet, badPath+"/credentials", nil)
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)

		rec = s.Request(http.MethodPost, badPath+"/credentials", map[string]any{
			"name": "primary",
			"credentials": map[string]any{
				"type":    "api_key",
				"api_key": "secret",
			},
		})
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)

		rec = s.Request(http.MethodPut, badPath+"/credentials/"+ulid.Make().String(), map[string]any{
			"name": "primary",
			"credentials": map[string]any{
				"type":    "api_key",
				"api_key": "secret",
			},
		})
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)

		rec = s.Request(http.MethodPut, "/v2/providers/"+ulid.Make().String()+"/credentials/not-a-ulid", map[string]any{
			"name": "primary",
			"credentials": map[string]any{
				"type":    "api_key",
				"api_key": "secret",
			},
		})
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
	})

	s.Run("Validation", func() {
		rec := s.Request(http.MethodPost, "/v2/providers", map[string]any{"name": "only-name"})
		s.AssertValidationDetail(rec, 3)
	})

	s.Run("DuplicateSlugOnCreate", func() {
		first := s.createProviderViaAPI()
		dup := sampleProviderPayload()
		dup["slug"] = first.Slug
		rec := s.Request(http.MethodPost, "/v2/providers", dup)
		s.AssertAPIError(rec, http.StatusConflict, "provider already exists")
	})

	s.Run("DuplicateSlugOnUpdate", func() {
		first := s.createProviderViaAPI()
		second := s.createProviderViaAPI()
		rec := s.Request(http.MethodPut, "/v2/providers/"+first.ID.String(), providerUpdatePayload(
			first.ID, "Renamed", first.Endpoint, first.CatalogURL,
		))
		s.Equal(http.StatusOK, rec.Code)

		rec = s.Request(http.MethodPut, "/v2/providers/"+first.ID.String(), map[string]any{
			"id":          first.ID.String(),
			"name":        first.Name,
			"slug":        second.Slug,
			"endpoint":    first.Endpoint,
			"catalog_url": first.CatalogURL,
		})
		s.AssertAPIError(rec, http.StatusConflict, "provider already exists")
	})

	s.Run("DeleteRestricted", func() {
		s.useMock(func(b *mock.Store) {
			b.OnDeleteProvider = func(ulid.ULID) (sql.Result, error) {
				return nil, errors.TidalErrDeleteRestricted
			}
		})
		rec := s.Request(http.MethodDelete, "/v2/providers/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusConflict, "provider cannot be deleted because other records depend on it")
	})

	s.Run("MissingIDOnPut", func() {
		first := s.createProviderViaAPI()
		rec := s.Request(http.MethodPut, "/v2/providers/"+first.ID.String(), map[string]any{
			"name":        "no-id",
			"endpoint":    first.Endpoint,
			"catalog_url": first.CatalogURL,
		})
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id required for this operation")
	})

	s.Run("IDMismatchOnPut", func() {
		first := s.createProviderViaAPI()
		rec := s.Request(http.MethodPut, "/v2/providers/"+first.ID.String(), providerUpdatePayload(
			ulid.Make(), "Mismatch", first.Endpoint, first.CatalogURL,
		))
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id does not match request id")
	})

	s.Run("UpdateNotFound", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/providers/"+missing.String(), providerUpdatePayload(
			missing, "Ghost", "https://api.example.com", "https://example.com/catalog",
		))
		s.AssertAPIError(rec, http.StatusNotFound, "provider not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/providers/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "provider not found")
	})

	s.Run("InvalidJSON", func() {
		s.Run("Create", func() {
			rec := s.RequestRaw(http.MethodPost, "/v2/providers", "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse provider data")
		})
		s.Run("Update", func() {
			first := s.createProviderViaAPI()
			rec := s.RequestRaw(http.MethodPut, "/v2/providers/"+first.ID.String(), "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse provider data")
		})
		s.Run("CreateCredential", func() {
			first := s.createProviderViaAPI()
			rec := s.RequestRaw(http.MethodPost, "/v2/providers/"+first.ID.String()+"/credentials", "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse provider credential data")
		})
	})

	s.Run("UpdateIgnoresCredentialsPayload", func() {
		first := s.createProviderViaAPI()
		rec := s.Request(http.MethodPut, "/v2/providers/"+first.ID.String(), map[string]any{
			"id":          first.ID.String(),
			"name":        first.Name,
			"endpoint":    first.Endpoint,
			"catalog_url": first.CatalogURL,
			"credentials": map[string]any{
				"type":    "api_key",
				"api_key": "secret",
			},
		})
		s.Equal(http.StatusOK, rec.Code)

		var out api.Provider
		s.DecodeJSON(rec, &out)
		s.Equal(first.ID, out.ID)
	})
}

//=============================================================================
// Provider Credentials
//=============================================================================

func providerCredentialPayload(name, apiKey string, isDefault bool) map[string]any {
	return map[string]any{
		"name":       name,
		"is_default": isDefault,
		"credentials": map[string]any{
			"type":    "api_key",
			"api_key": apiKey,
		},
	}
}

func providerCredentialRenamePayload(name string) map[string]any {
	return map[string]any{
		"name": name,
	}
}

func providerCredentialSetDefaultPayload(isDefault bool) map[string]any {
	return map[string]any{
		"is_default": isDefault,
	}
}

func (s *v2APISuite) enableCoffer(ctx context.Context) {
	orig, err := config.Get()
	s.Require().NoError(err)

	conf := orig
	conf.Coffer = config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferDefaultPEM),
		},
	}
	s.Require().NoError(config.Set(conf))
	s.T().Cleanup(func() {
		s.Require().NoError(config.Set(orig))
	})

	lck, err := conf.Coffer.Keys[coffer.DefaultNamespace].Locker()
	s.Require().NoError(err)

	keyRow, err := coffer.NewCofferKeyRow(coffer.DefaultNamespace, lck)
	s.Require().NoError(err)
	s.Require().NoError(s.SQLiteStore.CreateCofferKey(ctx, keyRow))
	s.Require().NoError(coffer.Init(ctx, s.SQLiteStore, conf.Coffer))
}

// TestV2ProviderCredentialsCRUD verifies nested provider credential CRUD semantics.
func (s *v2APISuite) TestV2ProviderCredentialsCRUD() {
	ctx := context.Background()
	s.enableCoffer(ctx)

	provider := s.createProviderViaAPI()
	base := "/v2/providers/" + provider.ID.String() + "/credentials"

	var created api.ProviderCredential
	var createdSecretID ulid.ULID

	s.Run("Create", func() {
		rec := s.Request(http.MethodPost, base, providerCredentialPayload("Primary", "initial-secret", true))
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)

		s.Equal("Primary", created.Name)
		s.Equal(client.AuthTypeAPIKey, created.AuthType)
		s.True(created.IsDefault)
		s.False(created.Created.IsZero())
		s.False(created.Modified.IsZero())

		rows, err := s.SQLiteStore.ListProviderCredentials(ctx, (&filter.Filter{}).Where("provider_id", filter.Eq, provider.ID))
		s.Require().NoError(err)
		s.Require().Len(rows, 1)
		createdSecretID = rows[0].SecretID
		s.False(createdSecretID.IsZero())

		var raw map[string]any
		s.DecodeJSON(rec, &raw)
		cred, ok := raw["credentials"].(map[string]any)
		s.False(ok, "credentials payload must never be returned")
		s.Nil(cred)
		_, hasSecretID := raw["secret_id"]
		s.False(hasSecretID, "secret_id must not be returned")
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, base, nil)
		s.Equal(http.StatusOK, rec.Code)

		var list api.ProviderCredentialList
		s.DecodeJSON(rec, &list)
		s.Require().Len(list.Credentials, 1)
		s.Equal(created.Name, list.Credentials[0].Name)
	})

	s.Run("Update", func() {
		rec := s.Request(http.MethodPut, base+"/"+createdSecretID.String(), providerCredentialRenamePayload("Renamed"))
		s.Equal(http.StatusOK, rec.Code)

		var updated api.ProviderCredential
		s.DecodeJSON(rec, &updated)
		s.Equal("Renamed", updated.Name)
		s.True(updated.IsDefault)
		s.Equal(client.AuthTypeAPIKey, updated.AuthType)

		rows, err := s.SQLiteStore.ListProviderCredentials(ctx, (&filter.Filter{}).Where("provider_id", filter.Eq, provider.ID))
		s.Require().NoError(err)
		s.Require().Len(rows, 1)
		updatedSecretID := rows[0].SecretID
		s.Equal(createdSecretID, updatedSecretID)
		s.Equal("Renamed", rows[0].Name)

		created = updated
		createdSecretID = updatedSecretID
	})

	s.Run("SetDefault", func() {
		rec := s.Request(http.MethodPost, base, providerCredentialPayload("Secondary", "secondary-secret", false))
		s.Equal(http.StatusCreated, rec.Code)

		rows, err := s.SQLiteStore.ListProviderCredentials(ctx, (&filter.Filter{}).Where("provider_id", filter.Eq, provider.ID))
		s.Require().NoError(err)
		s.Require().Len(rows, 2)

		var secondarySecretID ulid.ULID
		for _, row := range rows {
			if row.Name == "Secondary" {
				secondarySecretID = row.SecretID
			}
		}
		s.False(secondarySecretID.IsZero())

		rec = s.Request(http.MethodPost, base+"/"+secondarySecretID.String()+"/set-default", nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rows, err = s.SQLiteStore.ListProviderCredentials(ctx, (&filter.Filter{}).Where("provider_id", filter.Eq, provider.ID))
		s.Require().NoError(err)
		s.Require().Len(rows, 2)

		var defaultCount int
		for _, row := range rows {
			if row.IsDefault {
				defaultCount++
				s.Equal(secondarySecretID, row.SecretID)
			}
		}
		s.Equal(1, defaultCount)
		createdSecretID = secondarySecretID
	})

	s.Run("UpdateSetDefault", func() {
		rec := s.Request(http.MethodPut, base+"/"+createdSecretID.String(), providerCredentialSetDefaultPayload(false))
		s.Equal(http.StatusOK, rec.Code)

		rows, err := s.SQLiteStore.ListProviderCredentials(ctx, (&filter.Filter{}).Where("provider_id", filter.Eq, provider.ID))
		s.Require().NoError(err)

		var defaultCount int
		for _, row := range rows {
			if row.IsDefault {
				defaultCount++
			}
		}
		s.Equal(0, defaultCount)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, base+"/"+createdSecretID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rec = s.Request(http.MethodGet, base, nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.ProviderCredentialList
		s.DecodeJSON(rec, &list)
		s.Len(list.Credentials, 1)

		_, err := s.SQLiteStore.RetrieveCofferSecret(ctx, coffer.ProviderCredentialsNamespace, createdSecretID)
		s.Require().Error(err, "deleted credential secret should be cleaned up")
	})
}

// TestV2ProviderCredentialsErrors verifies nested provider credential error handling.
func (s *v2APISuite) TestV2ProviderCredentialsErrors() {
	ctx := context.Background()
	provider := s.createProviderViaAPI()
	base := "/v2/providers/" + provider.ID.String() + "/credentials"

	s.Run("CreateRequiresCoffer", func() {
		rec := s.Request(http.MethodPost, base, providerCredentialPayload("Primary", "secret", true))
		s.AssertAPIError(rec, http.StatusInternalServerError, "could not store provider credentials")
	})

	s.enableCoffer(ctx)

	s.Run("Validation", func() {
		rec := s.Request(http.MethodPost, base, map[string]any{
			"credentials": map[string]any{
				"type": "api_key",
			},
		})
		s.AssertValidationDetail(rec, 2)

		rec = s.Request(http.MethodPut, base+"/"+ulid.Make().String(), map[string]any{})
		s.AssertValidationDetail(rec, 2)
	})

	s.Run("ProviderNotFound", func() {
		missing := "/v2/providers/" + ulid.Make().String() + "/credentials"
		rec := s.Request(http.MethodGet, missing, nil)
		s.AssertAPIError(rec, http.StatusNotFound, "provider not found")

		rec = s.Request(http.MethodPost, missing, providerCredentialPayload("Primary", "secret", true))
		s.AssertAPIError(rec, http.StatusNotFound, "provider not found")
	})

	s.Run("CredentialNotFound", func() {
		rec := s.Request(http.MethodPut, base+"/"+ulid.Make().String(), providerCredentialRenamePayload("Renamed"))
		s.AssertAPIError(rec, http.StatusNotFound, "provider credential not found")

		rec = s.Request(http.MethodDelete, base+"/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "provider credential not found")

		rec = s.Request(http.MethodPost, base+"/"+ulid.Make().String()+"/set-default", nil)
		s.AssertAPIError(rec, http.StatusNotFound, "provider credential not found")
	})

	s.Run("RejectsReadOnlyAuthType", func() {
		rec := s.Request(http.MethodPost, base, map[string]any{
			"name":      "Primary",
			"auth_type": "api_key",
			"credentials": map[string]any{
				"type":    "api_key",
				"api_key": "secret",
			},
		})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "read-only field auth_type: this field cannot be written by the user")
	})

	s.Run("CreateDefaultEnforcesSingular", func() {
		rec := s.Request(http.MethodPost, base, providerCredentialPayload("Primary", "secret-a", true))
		s.Equal(http.StatusCreated, rec.Code)
		rec = s.Request(http.MethodPost, base, providerCredentialPayload("Secondary", "secret-b", true))
		s.Equal(http.StatusCreated, rec.Code)

		rows, err := s.SQLiteStore.ListProviderCredentials(ctx, (&filter.Filter{}).Where("provider_id", filter.Eq, provider.ID))
		s.Require().NoError(err)
		var defaultCount int
		for _, row := range rows {
			if row.IsDefault {
				defaultCount++
			}
		}
		s.Equal(1, defaultCount)
	})
}

//=============================================================================
// Provider Models
//=============================================================================

// TestV2ProviderModelsList verifies nested GET /v2/providers/:id/models behavior.
func (s *v2APISuite) TestV2ProviderModelsList() {
	s.enableCoffer(context.Background())

	s.Run("FiltersByProvider", func() {
		providerA := s.createProviderViaAPI()
		providerB := s.createProviderViaAPI()
		modelA := s.createModelViaAPI(providerA.ID)
		_ = s.createModelViaAPI(providerB.ID)

		rec := s.Request(http.MethodGet, "/v2/providers/"+providerA.ID.String()+"/models", nil)
		s.Require().Equal(http.StatusOK, rec.Code)
		var list api.ModelList
		s.DecodeJSON(rec, &list)
		s.Require().Len(list.Models, 1)
		s.Equal(modelA.ID, list.Models[0].ID)
	})

	s.Run("ProviderNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/providers/"+ulid.Make().String()+"/models", nil)
		s.AssertAPIError(rec, http.StatusNotFound, "provider not found")
	})
}
