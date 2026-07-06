package server_test

// Integration tests for APIv2 model routes.

import (
	"context"
	"database/sql"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Fixtures
//=============================================================================

var modelCreateOmit = []string{"id", "slug", "created", "modified", "usage_id"}

// sampleModelPayload returns a unique POST /v2/models body bound to the given provider.
func sampleModelPayload(providerID ulid.ULID) map[string]any {
	store := storesuite.NewModel()
	store.ProviderID = ulid.NullULID{ULID: providerID, Valid: true}
	payload := mustCreatePayload(api.NewModel(store), modelCreateOmit...)
	payload["provider_id"] = providerID.String()
	return payload
}

// modelUpdatePayload returns a minimal valid model PUT body.
func modelUpdatePayload(id, providerID ulid.ULID, name string) map[string]any {
	return map[string]any{
		"id":          id.String(),
		"name":        name,
		"provider_id": providerID.String(),
	}
}

// createModelViaAPI creates a model through the test server and returns the decoded response.
func (s *v2APISuite) createModelViaAPI(providerID ulid.ULID) api.Model {
	rec := s.Request(http.MethodPost, "/v2/models", sampleModelPayload(providerID))
	s.Equal(http.StatusCreated, rec.Code)
	var out api.Model
	s.DecodeJSON(rec, &out)
	s.False(out.ID.IsZero())
	return out
}

//=============================================================================
// Model CRUD
//=============================================================================

// TestV2ModelsCRUD verifies create, retrieve, list, update, and delete for /v2/models.
func (s *v2APISuite) TestV2ModelsCRUD() {
	s.enableCoffer(context.Background())

	provider := s.createProviderViaAPI()

	var created api.Model
	s.Run("Create", func() {
		rec := s.Request(http.MethodPost, "/v2/models", sampleModelPayload(provider.ID))
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
		s.False(created.Created.IsZero())
		s.False(created.Modified.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/models/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/models", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.ModelList
		s.DecodeJSON(rec, &list)
		s.Len(list.Models, 1)
	})

	s.Run("Update", func() {
		rec := s.Request(http.MethodPut, "/v2/models/"+created.ID.String(), modelUpdatePayload(
			created.ID, provider.ID, "Updated Model",
		))
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/models/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rec = s.Request(http.MethodGet, "/v2/models/"+created.ID.String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "model not found")
	})
}

//=============================================================================
// Model Create
//=============================================================================

// TestV2ModelsCreate verifies model create rejects read-only usage_id on write.
func (s *v2APISuite) TestV2ModelsCreate() {
	s.enableCoffer(context.Background())

	provider := s.createProviderViaAPI()

	s.Run("RejectsUsageID", func() {
		payload := sampleModelPayload(provider.ID)
		payload["usage_id"] = ulid.Make().String()
		rec := s.Request(http.MethodPost, "/v2/models", payload)
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "read-only field usage_id: this field cannot be written by the user")
	})
}

//=============================================================================
// Model Errors
//=============================================================================

// TestV2ModelsErrors verifies model validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2ModelsErrors() {
	s.enableCoffer(context.Background())

	s.Run("MalformedULID", func() {
		badPath := "/v2/models/not-a-ulid"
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
	})

	s.Run("Validation", func() {
		rec := s.Request(http.MethodPost, "/v2/models", map[string]any{"name": "orphan"})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "missing provider_id: this field is required")
	})

	s.Run("DuplicateSlugOnCreate", func() {
		provider := s.createProviderViaAPI()
		first := s.createModelViaAPI(provider.ID)
		dup := sampleModelPayload(provider.ID)
		dup["slug"] = first.Slug
		rec := s.Request(http.MethodPost, "/v2/models", dup)
		s.AssertAPIError(rec, http.StatusConflict, "model already exists")
	})

	s.Run("DuplicateSlugOnUpdate", func() {
		provider := s.createProviderViaAPI()
		first := s.createModelViaAPI(provider.ID)
		second := s.createModelViaAPI(provider.ID)
		rec := s.Request(http.MethodPut, "/v2/models/"+first.ID.String(), map[string]any{
			"id":          first.ID.String(),
			"name":        first.Name,
			"slug":        second.Slug,
			"provider_id": provider.ID.String(),
		})
		s.AssertAPIError(rec, http.StatusConflict, "model already exists")
	})

	s.Run("DeleteRestricted", func() {
		s.useMock(func(b *mock.Store) {
			b.OnDeleteModel = func(ulid.ULID) (sql.Result, error) {
				return nil, errors.TidalErrDeleteRestricted
			}
		})
		rec := s.Request(http.MethodDelete, "/v2/models/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusConflict, "model cannot be deleted because other records depend on it")
	})

	s.Run("MissingIDOnPut", func() {
		provider := s.createProviderViaAPI()
		model := s.createModelViaAPI(provider.ID)
		rec := s.Request(http.MethodPut, "/v2/models/"+model.ID.String(), map[string]any{
			"name":        "no-id",
			"provider_id": provider.ID.String(),
		})
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id required for this operation")
	})

	s.Run("IDMismatchOnPut", func() {
		provider := s.createProviderViaAPI()
		first := s.createModelViaAPI(provider.ID)
		update := first
		update.ID = provider.ID
		rec := s.Request(http.MethodPut, "/v2/models/"+first.ID.String(), update)
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id does not match request id")
	})

	s.Run("UpdateNotFound", func() {
		provider := s.createProviderViaAPI()
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/models/"+missing.String(), modelUpdatePayload(
			missing, provider.ID, "Ghost",
		))
		s.AssertAPIError(rec, http.StatusNotFound, "model not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/models/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "model not found")
	})

	s.Run("InvalidJSON", func() {
		s.Run("Create", func() {
			rec := s.RequestRaw(http.MethodPost, "/v2/models", "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse model data")
		})
		s.Run("Update", func() {
			provider := s.createProviderViaAPI()
			model := s.createModelViaAPI(provider.ID)
			rec := s.RequestRaw(http.MethodPut, "/v2/models/"+model.ID.String(), "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse model data")
		})
	})
}
