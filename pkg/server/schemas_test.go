package server_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"testing"

	"go.rtnl.ai/endeavor/pkg/api/v2"
)

// TestV2SchemasEndpoints tests all schema endpoints.
func (s *ServerTestSuite) TestV2SchemasEndpoints() {
	var created api.Schema
	require := s.Require()

	s.Run("create JSON", func() {
		in := api.Schema{
			Name:     "person",
			Slug:     "person-schema",
			MimeType: "application/schema+json",
			Version:  "v1.2.3",
			Data:     `{"type":"object","properties":{"name":{"type":"string"}}}`,
		}
		response := s.Request(http.MethodPost, "/v2/schemas", in)
		require.Equal(http.StatusCreated, response.Code)
		s.DecodeJSON(response, &created)
		require.NotEmpty(created.ID)
	})

	s.Run("create upload", func() {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		require.NoError(writer.WriteField("name", "person"))
		require.NoError(writer.WriteField("mime_type", "application/schema+json"))
		require.NoError(writer.WriteField("version", "v1.2.3"))
		part, err := writer.CreateFormFile("file", "person.json")
		require.NoError(err)
		_, err = part.Write([]byte(`{"type":"object","properties":{"name":{"type":"string"}}}`))
		require.NoError(err)
		require.NoError(writer.Close())
		response := s.RequestRaw(http.MethodPost, "/v2/schemas", writer.FormDataContentType(), body.Bytes(), true)

		require.Equal(http.StatusCreated, response.Code)
		s.DecodeJSON(response, &created)
		require.NotEmpty(created.ID)
	})
}

// TestV2SchemasErrors tests error handling for schema endpoints.
func (s *ServerTestSuite) TestV2SchemasErrors() {
	require := s.Require()

	s.Run("invalid schema", func() {
		in := api.Schema{
			Name:     "person",
			Slug:     "person-schema",
			MimeType: "application/schema+json",
			Version:  "v1.2.3",
			Data:     "not-a-json-schema",
		}
		response := s.Request(http.MethodPost, "/v2/schemas", in)
		require.Equal(http.StatusUnprocessableEntity, response.Code)
	})
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2SchemaEndpointTODOPlaceholders(_ *testing.T) {}
