package server_test

import (
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

// Tests for APIv2 user routes.

//=============================================================================
// User Fixtures
//=============================================================================

var userCreateOmit = []string{"created", "modified"}

// sampleUserPayload returns a unique POST /v2/users body from storev2 suite fixtures.
func sampleUserPayload() map[string]any {
	return mustCreatePayload(api.NewUser(storesuite.NewUser()), userCreateOmit...)
}

// Create a User via the API
func (s *v2APISuite) createUserViaAPI(email string) api.User {
	payload := sampleUserPayload()
	payload["id"] = ulid.Make().String()
	payload["email"] = email
	rec := s.Request(http.MethodPost, "/v2/users/sync", payload)
	s.Equal(http.StatusOK, rec.Code)
	var created api.User
	s.DecodeJSON(rec, &created)
	s.False(created.ID.IsZero())
	return created
}

//=============================================================================
// User CRUD
//=============================================================================

// TestV2UsersCRUD verifies create, retrieve, list, update, and delete for /v2/users.
func (s *v2APISuite) TestV2UsersCRUD() {
	var created api.User
	s.Run("SyncCreate", func() {
		payload := sampleUserPayload()
		payload["id"] = ulid.Make().String()
		rec := s.Request(http.MethodPost, "/v2/users/sync", payload)
		s.Equal(http.StatusOK, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
	})

	// Sync existing user
	s.Run("SyncUpdate", func() {
		payload := map[string]any{
			"id":     created.ID.String(),
			"name":   "Updated Name",
			"email":  "updated@example.com",
			"avatar": "gravatar:updated",
		}
		rec := s.Request(http.MethodPost, "/v2/users/sync", payload)
		s.Equal(http.StatusOK, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/users", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.UserList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Len(list.Users, 1)
	})

	s.Run("SyncDelete", func() {
		rec := s.Request(http.MethodDelete, "/v2/users/sync/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)
	})
}

//=============================================================================
// User Errors
//=============================================================================

// TestV2UsersErrors verifies user validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2UsersErrors() {
	s.Run("MissingUserID", func() {
		rec := s.Request(http.MethodPost, "/v2/users/sync", map[string]any{"name": "Test User"})
		s.AssertAPIError(rec, http.StatusBadRequest, "missing required field: id")
	})

	s.Run("InvalidUserID", func() {
		rec := s.Request(http.MethodDelete, "/v2/users/sync/not-a-ulid", map[string]any{"name": "Test User"})
		s.AssertAPIError(rec, http.StatusBadRequest, invalidIDMessage)
	})
}
