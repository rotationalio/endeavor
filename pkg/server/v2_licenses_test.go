package server_test

// Integration tests for APIv2 license routes.

import (
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// License Fixtures
//=============================================================================

var licenseCreateOmit = []string{"id", "slug", "created", "modified"}

// sampleLicensePayload returns a unique POST /v2/licenses body from storev2 suite fixtures.
func sampleLicensePayload() map[string]any {
	return mustCreatePayload(api.NewLicense(storesuite.NewLicense()), licenseCreateOmit...)
}

// licenseUpdatePayload returns a minimal valid license PUT body.
func licenseUpdatePayload(id ulid.ULID, name string) map[string]any {
	return map[string]any{
		"id":   id.String(),
		"name": name,
	}
}

// createLicenseViaAPI creates a license through the test server and returns the decoded response.
func (s *v2APISuite) createLicenseViaAPI() api.License {
	rec := s.Request(http.MethodPost, "/v2/licenses", sampleLicensePayload())
	s.Equal(http.StatusCreated, rec.Code)
	var out api.License
	s.DecodeJSON(rec, &out)
	s.False(out.ID.IsZero())
	return out
}

//=============================================================================
// License CRUD
//=============================================================================

// TestV2LicensesCRUD verifies create, retrieve, list, update, and delete for /v2/licenses.
func (s *v2APISuite) TestV2LicensesCRUD() {
	var created api.License
	s.Run("Create", func() {
		rec := s.Request(http.MethodPost, "/v2/licenses", sampleLicensePayload())
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
		s.False(created.Created.IsZero())
		s.False(created.Modified.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/licenses/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/licenses", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.LicenseList
		s.DecodeJSON(rec, &list)
		s.NotNil(list.Page)
		s.Len(list.Licenses, 1)
	})

	s.Run("Update", func() {
		rec := s.Request(http.MethodPut, "/v2/licenses/"+created.ID.String(), licenseUpdatePayload(
			created.ID, "Updated License",
		))
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/licenses/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rec = s.Request(http.MethodGet, "/v2/licenses/"+created.ID.String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "license not found")
	})
}

//=============================================================================
// License Errors
//=============================================================================

// TestV2LicensesErrors verifies license validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2LicensesErrors() {
	s.Run("MalformedULID", func() {
		badPath := "/v2/licenses/not-a-ulid"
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
		rec := s.Request(http.MethodPost, "/v2/licenses", map[string]any{})
		s.AssertAPIError(rec, http.StatusUnprocessableEntity, "missing name: this field is required")
	})

	s.Run("DuplicateSlugOnCreate", func() {
		first := s.createLicenseViaAPI()
		dup := sampleLicensePayload()
		dup["slug"] = first.Slug
		rec := s.Request(http.MethodPost, "/v2/licenses", dup)
		s.AssertAPIError(rec, http.StatusConflict, "license already exists")
	})

	s.Run("DuplicateSlugOnUpdate", func() {
		first := s.createLicenseViaAPI()
		second := s.createLicenseViaAPI()
		rec := s.Request(http.MethodPut, "/v2/licenses/"+first.ID.String(), map[string]any{
			"id":   first.ID.String(),
			"name": first.Name,
			"slug": second.Slug,
		})
		s.AssertAPIError(rec, http.StatusConflict, "license already exists")
	})

	s.Run("MissingIDOnPut", func() {
		first := s.createLicenseViaAPI()
		rec := s.Request(http.MethodPut, "/v2/licenses/"+first.ID.String(), map[string]any{
			"name": "no-id",
		})
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id required for this operation")
	})

	s.Run("IDMismatchOnPut", func() {
		first := s.createLicenseViaAPI()
		rec := s.Request(http.MethodPut, "/v2/licenses/"+first.ID.String(), licenseUpdatePayload(
			ulid.Make(), "Mismatch",
		))
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id does not match request id")
	})

	s.Run("UpdateNotFound", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/licenses/"+missing.String(), licenseUpdatePayload(
			missing, "Ghost",
		))
		s.AssertAPIError(rec, http.StatusNotFound, "license not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/licenses/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "license not found")
	})

	s.Run("InvalidJSON", func() {
		s.Run("Create", func() {
			rec := s.RequestRaw(http.MethodPost, "/v2/licenses", "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse license data")
		})
		s.Run("Update", func() {
			first := s.createLicenseViaAPI()
			rec := s.RequestRaw(http.MethodPut, "/v2/licenses/"+first.ID.String(), "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse license data")
		})
	})
}
