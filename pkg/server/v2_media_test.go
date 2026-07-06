package server_test

import (
	"net/http"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Media Fixtures
//=============================================================================

var mediaCreateOmit = []string{"id", "checmsum", "file_size", "created_by", "converted_from", "created", "modified"}

// sampleMediaPayload returns a unique POST /v2/media body from storev2 suite fixtures.
func sampleMediaPayload() map[string]any {
	return mustCreatePayload(api.NewMedia(storesuite.NewMedia()), mediaCreateOmit...)
}

// mediaUpdatePayload returns a minimal valid media PUT body.
func mediaUpdatePayload(name, description, contentType string) map[string]any {
	return map[string]any{
		"name":         name,
		"description":  description,
		"content_type": contentType,
	}
}

//=============================================================================
// Media CRUD
//=============================================================================

// TestV2MediaCRUD verifies create, retrieve, list, update, and delete for /v2/media.
func (s *v2APISuite) TestV2MediaCRUD() {
	var created api.Media
	user := s.createUserViaAPI("media-user")
	s.setAuthUser(user.ID)

	s.Run("Create", func() {
		payload := sampleMediaPayload()
		rec := s.Request(http.MethodPost, "/v2/media", payload)
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/media/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
		var retrieved api.Media
		s.DecodeJSON(rec, &retrieved)
		s.Equal(created.ID, retrieved.ID)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/media", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.MediaList
		s.DecodeJSON(rec, &list)
		s.Equal(1, len(list.Media))
		s.Equal(created.ID, list.Media[0].ID)
	})

	s.Run("Update", func() {
		payload := mediaUpdatePayload("Updated Media", created.Description, created.ContentType)
		rec := s.Request(http.MethodPut, "/v2/media/"+created.ID.String(), payload)
		s.Equal(http.StatusOK, rec.Code)
		var updated api.Media
		s.DecodeJSON(rec, &updated)
		s.Equal(created.ID, updated.ID)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/media/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)
	})
}

//=============================================================================
// Media Errors
//=============================================================================

// TestV2MediaErrors verifies error responses for malformed ULID, validation, and conflict.
func (s *v2APISuite) TestV2MediaErrors() {
	s.Run("MalformedULID", func() {
		badPath := "/v2/media/not-a-ulid"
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
		rec := s.Request(http.MethodPost, "/v2/media", map[string]any{})
		s.AssertValidationDetail(rec, 2)
	})

	s.Run("UpdateNotFound", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/media/"+missing.String(), mediaUpdatePayload("x", "x", "x"))
		s.AssertAPIError(rec, http.StatusNotFound, "media not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/media/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "media not found")
	})

	s.Run("AlreadyExists", func() {
		// Create a user for the uploaded file
		user := s.createUserViaAPI("media-user")
		s.setAuthUser(user.ID)
		payload := sampleMediaPayload()

		// First upload should work
		rec := s.Request(http.MethodPost, "/v2/media", payload)
		s.Equal(http.StatusCreated, rec.Code)

		// Second upload should be a conflict
		rec = s.Request(http.MethodPost, "/v2/media", payload)
		s.AssertAPIError(rec, http.StatusConflict, "this file was already uploaded")
	})
}
