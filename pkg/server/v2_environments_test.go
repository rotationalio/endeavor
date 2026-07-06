package server_test

import (
	"context"
	"net/http"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Environment Fixtures
//=============================================================================

var environmentCreateOmit = []string{"id", "created", "modified"}

// sampleEnvironmentPayload returns a unique POST /v2/environments body from storev2 suite fixtures.
func sampleEnvironmentPayload() map[string]any {
	return mustCreatePayload(api.NewEnvironment(storesuite.NewEnvironment()), environmentCreateOmit...)
}

// environmentUpdatePayload returns a minimal valid environment PUT body.
func environmentUpdatePayload(name, slug, description, version string, region int16, provider api.Provider) map[string]any {
	return map[string]any{
		"name":        name,
		"slug":        slug,
		"description": description,
		"version":     version,
		"region":      region,
		"provider":    provider,
	}
}

//=============================================================================
// Environment CRUD
//=============================================================================

// TestV2EnvironmentsCRUD verifies create, retrieve, list, update, and delete for /v2/environments.
func (s *v2APISuite) TestV2EnvironmentsCRUD() {
	// Create related objects
	s.enableCoffer(context.Background())
	provider := s.createProviderViaAPI()

	var created api.Environment
	s.Run("Create", func() {
		payload := sampleEnvironmentPayload()
		payload["provider"] = provider
		rec := s.Request(http.MethodPost, "/v2/environments", payload)
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/environments/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
		var retrieved api.Environment
		s.DecodeJSON(rec, &retrieved)
		s.Equal(created.ID, retrieved.ID)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/environments", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.EnvironmentList
		s.DecodeJSON(rec, &list)
		s.Equal(1, len(list.Environments))
		s.Equal(created.ID, list.Environments[0].ID)
	})

	s.Run("Update", func() {
		payload := environmentUpdatePayload(
			"Updated Environment", created.Slug, created.Description, created.Version, created.Region, provider,
		)
		rec := s.Request(http.MethodPut, "/v2/environments/"+created.ID.String(), payload)
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/environments/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)
	})
}

//=============================================================================
// Environment Errors
//=============================================================================

// TestV2EnvironmentsErrors verifies environment validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2EnvironmentsErrors() {
	s.Run("MalformedULID", func() {
		badPath := "/v2/environments/not-a-ulid"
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
		rec := s.Request(http.MethodPost, "/v2/environments", map[string]any{"name": "only-name"})
		s.AssertValidationDetail(rec, 2)
	})

	s.Run("UpdateNotFound", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/environments/"+missing.String(), environmentUpdatePayload("x", "x", "x", "x", 0, api.Provider{ID: ulid.Make()}))
		s.AssertAPIError(rec, http.StatusNotFound, "environment not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/environments/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "environment not found")
	})
}
