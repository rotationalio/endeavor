package server_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/gimlet/auth"
)

// The HTMX partial must use the authenticated thumbnail route, never the
// internal blob URI.
func (s *ServerTestSuite) TestV2MediaThumbnailUsesPublicURL() {
	// Create a test user token
	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, storesuite.UserAID)
	var err error
	s.Token, err = s.Auth.CreateAccessToken(claims)
	require.NoError(s.T(), err)

	// Prepare and upload the test media
	imageData, err := os.ReadFile("../images/testdata/logo.png")
	require.NoError(s.T(), err)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "thumbnail-test.png")
	require.NoError(s.T(), err)
	_, err = part.Write(imageData)
	require.NoError(s.T(), err)
	require.NoError(s.T(), writer.Close())

	upload := s.RequestRaw(http.MethodPost, "/v2/media", writer.FormDataContentType(), body.Bytes(), true)
	require.Equal(s.T(), http.StatusCreated, upload.Code, upload.Body.String())
	var media api.Media
	require.NoError(s.T(), json.Unmarshal(upload.Body.Bytes(), &media))

	// Request the HTMX-only partial from its dedicated UI endpoint.
	request := httptest.NewRequest(http.MethodGet, "/v2/media/"+media.ID.String()+"/thumbnail/ui", nil)
	request.Header.Set("Authorization", "Bearer "+s.Token)
	request.Header.Set(htmx.HXRequest, "true")
	response := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(response, request)

	// Verify the response was correctly rendered
	require.Equal(s.T(), http.StatusOK, response.Code, response.Body.String())
	require.Contains(s.T(), response.Body.String(), `src="/v2/media/`+media.ID.String()+`/thumbnail"`)
	require.NotContains(s.T(), response.Body.String(), "#ZgotmplZ")

	// The thumbnail URL must return bytes.
	request = httptest.NewRequest(http.MethodGet, "/v2/media/"+media.ID.String()+"/thumbnail", nil)
	request.Header.Set("Authorization", "Bearer "+s.Token)
	response = httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(response, request)
	require.Equal(s.T(), http.StatusOK, response.Code, response.Body.String())
	require.Contains(s.T(), response.Header().Get("Content-Type"), "image/")
	require.NotContains(s.T(), response.Body.String(), "<img")
}

// TestV2MediaEndpoints tests all media endpoints.
func (s *ServerTestSuite) TestV2MediaEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 media endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2MediaErrors tests error handling for media endpoints.
func (s *ServerTestSuite) TestV2MediaErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 media endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2MediaEndpointTODOPlaceholders(_ *testing.T) {}
