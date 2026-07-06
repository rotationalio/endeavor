package server_test

// Integration tests for APIv2 provider routes.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider Fixtures
//=============================================================================

var providerCreateOmit = []string{"id", "slug", "created", "modified", "usage", "catalog_cached"}

// sampleProviderPayload returns a unique POST /v2/providers body from storev2 suite fixtures.
func sampleProviderPayload() map[string]any {
	return mustCreatePayload(api.NewProvider(storesuite.NewProvider()), providerCreateOmit...)
}

// sampleProviderPayloadWithCredentials returns a provider create payload with credentials DTO.
func sampleProviderPayloadWithCredentials() map[string]any {
	payload := sampleProviderPayload()
	payload["credentials"] = map[string]any{
		"type":    "api_key",
		"api_key": "test-provider-key",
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

//=============================================================================
// Provider Create
//=============================================================================

// TestV2ProvidersCreate verifies provider create semantics for read-only and opaque fields.
func (s *v2APISuite) TestV2ProvidersCreate() {
	s.Run("RejectsUsage", func() {
		payload := sampleProviderPayload()
		payload["usage"] = map[string]any{
			"tasks":          1,
			"deployed_tasks": 1,
			"tokens":         1000,
			"cost":           1000,
		}
		rec := s.Request(http.MethodPost, "/v2/providers", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "read-only field usage: this field cannot be written by the user")
	})

	s.Run("IgnoresCredentialsID", func() {
		payload := sampleProviderPayload()
		payload["credentials_id"] = ulid.Make().String()
		rec := s.Request(http.MethodPost, "/v2/providers", payload)
		s.Equal(http.StatusCreated, rec.Code)
	})

	s.Run("CredentialsRequiresCoffer", func() {
		rec := s.Request(http.MethodPost, "/v2/providers", sampleProviderPayloadWithCredentials())
		s.AssertAPIError(rec, http.StatusInternalServerError, "could not store provider credentials")
	})
}

//=============================================================================
// Provider Errors
//=============================================================================

// TestV2ProvidersErrors verifies provider validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2ProvidersErrors() {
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

		rec := s.Request(http.MethodPost, badPath+"/set-credentials", map[string]any{
			"type":    "api_key",
			"api_key": "secret",
		})
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
	})

	s.Run("Validation", func() {
		rec := s.Request(http.MethodPost, "/v2/providers", map[string]any{"name": "only-name"})
		s.AssertValidationDetail(rec, 2)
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
		s.Run("SetCredentials", func() {
			first := s.createProviderViaAPI()
			rec := s.RequestRaw(http.MethodPost, "/v2/providers/"+first.ID.String()+"/set-credentials", "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse credentials data")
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

	s.Run("UpdateIgnoresCredentialsID", func() {
		first := s.createProviderViaAPI()
		rec := s.Request(http.MethodPut, "/v2/providers/"+first.ID.String(), map[string]any{
			"id":             first.ID.String(),
			"name":           first.Name,
			"endpoint":       first.Endpoint,
			"catalog_url":    first.CatalogURL,
			"credentials_id": ulid.Make().String(),
		})
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("SetCredentialsProviderNotFound", func() {
		rec := s.Request(http.MethodPost, "/v2/providers/"+ulid.Make().String()+"/set-credentials", map[string]any{
			"type":    "api_key",
			"api_key": "secret",
		})
		s.AssertAPIError(rec, http.StatusNotFound, "provider not found")
	})

	s.Run("SetCredentialsValidation", func() {
		first := s.createProviderViaAPI()
		rec := s.Request(http.MethodPost, "/v2/providers/"+first.ID.String()+"/set-credentials", map[string]any{
			"type": "api_key",
		})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "missing api_key: this field is required")
	})

	s.Run("SetCredentialsRequiresCoffer", func() {
		first := s.createProviderViaAPI()
		rec := s.Request(http.MethodPost, "/v2/providers/"+first.ID.String()+"/set-credentials", map[string]any{
			"type":    "api_key",
			"api_key": "secret",
		})
		s.AssertAPIError(rec, http.StatusInternalServerError, "could not store provider credentials")
	})

	s.Run("SetCredentialsHappyPath", func() {
		ctx := context.Background()

		// Setup: enable coffer for this test and restore config afterwards.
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

		// Setup: seed the active coffer key row and initialize coffer wrappers.
		lck, err := conf.Coffer.Keys[coffer.DefaultNamespace].Locker()
		s.Require().NoError(err)

		keyRow, err := coffer.NewCofferKeyRow(coffer.DefaultNamespace, lck)
		s.Require().NoError(err)
		s.Require().NoError(s.SQLiteStore.CreateCofferKey(ctx, keyRow))
		s.Require().NoError(coffer.Init(ctx, s.SQLiteStore, conf.Coffer))

		// Setup: create a provider with credentials and capture the original secret ID.
		createRec := s.Request(http.MethodPost, "/v2/providers", sampleProviderPayloadWithCredentials())
		s.Equal(http.StatusCreated, createRec.Code)

		var first api.Provider
		s.DecodeJSON(createRec, &first)
		s.False(first.ID.IsZero())

		original, err := s.SQLiteStore.RetrieveProvider(ctx, first.ID)
		s.Require().NoError(err)
		s.True(original.Credentials.Valid)
		originalCredID := original.Credentials.ULID
		s.NotEqual(ulid.Zero, originalCredID)

		_, err = s.SQLiteStore.RetrieveCofferSecret(ctx, coffer.ProviderCredentialsNamespace, originalCredID)
		s.Require().NoError(err)

		// Testing step: rotate provider credentials through the API endpoint.
		rec := s.Request(http.MethodPost, "/v2/providers/"+first.ID.String()+"/set-credentials", map[string]any{
			"type":    "api_key",
			"api_key": "rotated-secret",
		})
		s.Equal(http.StatusOK, rec.Code)

		// Assertions: response references the same provider and rotation persisted.
		var out api.Provider
		s.DecodeJSON(rec, &out)
		s.Equal(first.ID, out.ID)

		stored, err := s.SQLiteStore.RetrieveProvider(ctx, first.ID)
		s.Require().NoError(err)
		s.True(stored.Credentials.Valid)
		s.NotEqual(ulid.Zero, stored.Credentials.ULID)
		s.NotEqual(originalCredID, stored.Credentials.ULID, "credentials secret id should be rotated")

		// Assertions: the new credentials secret exists in coffer storage.
		secret, err := s.SQLiteStore.RetrieveCofferSecret(ctx, coffer.ProviderCredentialsNamespace, stored.Credentials.ULID)
		s.Require().NoError(err)

		// Assertions: secret plaintext matches the rotated credentials payload.
		plaintext, err := lck.Open(coffer.ProviderCredentialsNamespace, secret.Ciphertext)
		s.Require().NoError(err)

		var rotated client.Credentials
		s.Require().NoError(json.Unmarshal(plaintext, &rotated))
		s.Equal(client.AuthTypeAPIKey, rotated.Type)
		s.Equal("rotated-secret", rotated.APIKey)
	})
}

//=============================================================================
// Provider Models
//=============================================================================

// TestV2ProviderModelsList verifies nested GET /v2/providers/:id/models behavior.
func (s *v2APISuite) TestV2ProviderModelsList() {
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
