package server_test

import (
	"database/sql"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	storesuite "go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Schema Fixtures
//=============================================================================

var schemaCreateOmit = []string{"id", "slug", "created", "modified"}

// sampleSchemaPayload returns a unique POST /v2/schemas body.
func sampleSchemaPayload() map[string]any {
	return mustCreatePayload(api.NewSchema(storesuite.NewSchema()), schemaCreateOmit...)
}

// schemaUpdatePayload returns a minimal valid schema PUT body.
func schemaUpdatePayload(id ulid.ULID, name string) map[string]any {
	return map[string]any{
		"id":        id.String(),
		"name":      name,
		"mime_type": "application/json",
		"version":   "1.0.0",
	}
}

// createSchemaViaAPI creates a schema through the test server and returns the decoded response.
func (s *v2APISuite) createSchemaViaAPI() api.Schema {
	rec := s.Request(http.MethodPost, "/v2/schemas", sampleSchemaPayload())
	s.Equal(http.StatusCreated, rec.Code)
	var out api.Schema
	s.DecodeJSON(rec, &out)
	s.False(out.ID.IsZero())
	return out
}

//=============================================================================
// Schema CRUD
//=============================================================================

// TestV2SchemasCRUD verifies create, retrieve, list, update, and delete for /v2/schemas.
func (s *v2APISuite) TestV2SchemasCRUD() {
	var created api.Schema
	s.Run("Create", func() {
		rec := s.Request(http.MethodPost, "/v2/schemas", sampleSchemaPayload())
		s.Equal(http.StatusCreated, rec.Code)
		s.DecodeJSON(rec, &created)
		s.False(created.ID.IsZero())
		s.NotEmpty(created.Slug)
		s.False(created.Created.IsZero())
		s.False(created.Modified.IsZero())
	})

	s.Run("Retrieve", func() {
		rec := s.Request(http.MethodGet, "/v2/schemas/"+created.ID.String(), nil)
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("List", func() {
		rec := s.Request(http.MethodGet, "/v2/schemas", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.SchemaList
		s.DecodeJSON(rec, &list)
		s.Len(list.Schemas, 1)
	})

	s.Run("ListByMimeType", func() {
		other := sampleSchemaPayload()
		other["name"] = "Text Schema"
		other["slug"] = "text-schema"
		other["mime_type"] = "text/plain"
		rec := s.Request(http.MethodPost, "/v2/schemas", other)
		s.Equal(http.StatusCreated, rec.Code)

		rec = s.Request(http.MethodGet, "/v2/schemas?mime_type=application/json", nil)
		s.Equal(http.StatusOK, rec.Code)
		var list api.SchemaList
		s.DecodeJSON(rec, &list)
		s.Len(list.Schemas, 1)
		s.Equal("application/json", list.Schemas[0].MimeType)
	})

	s.Run("Update", func() {
		rec := s.Request(http.MethodPut, "/v2/schemas/"+created.ID.String(), schemaUpdatePayload(
			created.ID, "Updated Schema",
		))
		s.Equal(http.StatusOK, rec.Code)
	})

	s.Run("Delete", func() {
		rec := s.Request(http.MethodDelete, "/v2/schemas/"+created.ID.String(), nil)
		s.Equal(http.StatusNoContent, rec.Code)

		rec = s.Request(http.MethodGet, "/v2/schemas/"+created.ID.String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "schema not found")
	})
}

//=============================================================================
// Schema Errors
//=============================================================================

// TestV2SchemasErrors verifies schema validation, conflict, and parse error responses.
func (s *v2APISuite) TestV2SchemasErrors() {
	s.Run("MalformedULID", func() {
		badPath := "/v2/schemas/not-a-ulid"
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
		rec := s.Request(http.MethodPost, "/v2/schemas", map[string]any{"name": "schema"})
		s.AssertValidationDetail(rec, 2)
	})

	s.Run("DuplicateSlugOnCreate", func() {
		first := s.createSchemaViaAPI()
		dup := sampleSchemaPayload()
		dup["slug"] = first.Slug
		rec := s.Request(http.MethodPost, "/v2/schemas", dup)
		s.AssertAPIError(rec, http.StatusConflict, "schema already exists")
	})

	s.Run("DuplicateSlugOnUpdate", func() {
		first := s.createSchemaViaAPI()
		second := s.createSchemaViaAPI()
		rec := s.Request(http.MethodPut, "/v2/schemas/"+first.ID.String(), map[string]any{
			"id":        first.ID.String(),
			"name":      first.Name,
			"slug":      second.Slug,
			"mime_type": first.MimeType,
			"version":   first.Version,
		})
		s.AssertAPIError(rec, http.StatusConflict, "schema already exists")
	})

	s.Run("DeleteRestricted", func() {
		s.useMock(func(b *mock.Store) {
			b.OnDeleteSchema = func(ulid.ULID) (sql.Result, error) {
				return nil, errors.TidalErrDeleteRestricted
			}
		})
		rec := s.Request(http.MethodDelete, "/v2/schemas/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusConflict, "schema cannot be deleted because other records depend on it")
	})

	s.Run("MissingIDOnPut", func() {
		schema := s.createSchemaViaAPI()
		rec := s.Request(http.MethodPut, "/v2/schemas/"+schema.ID.String(), map[string]any{
			"name":      "no-id",
			"mime_type": schema.MimeType,
			"version":   schema.Version,
		})
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id required for this operation")
	})

	s.Run("IDMismatchOnPut", func() {
		schema := s.createSchemaViaAPI()
		rec := s.Request(http.MethodPut, "/v2/schemas/"+schema.ID.String(), schemaUpdatePayload(
			ulid.Make(), "Mismatch",
		))
		s.AssertAPIError(rec, http.StatusBadRequest, "resource id does not match request id")
	})

	s.Run("UpdateNotFound", func() {
		missing := ulid.Make()
		rec := s.Request(http.MethodPut, "/v2/schemas/"+missing.String(), schemaUpdatePayload(
			missing, "Ghost",
		))
		s.AssertAPIError(rec, http.StatusNotFound, "schema not found")
	})

	s.Run("RetrieveNotFound", func() {
		rec := s.Request(http.MethodGet, "/v2/schemas/"+ulid.Make().String(), nil)
		s.AssertAPIError(rec, http.StatusNotFound, "schema not found")
	})

	s.Run("InvalidJSON", func() {
		s.Run("Create", func() {
			rec := s.RequestRaw(http.MethodPost, "/v2/schemas", "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse schema data")
		})
		s.Run("Update", func() {
			schema := s.createSchemaViaAPI()
			rec := s.RequestRaw(http.MethodPut, "/v2/schemas/"+schema.ID.String(), "application/json", []byte(`{not json`), true)
			s.AssertAPIError(rec, http.StatusBadRequest, "could not parse schema data")
		})
	})
}
