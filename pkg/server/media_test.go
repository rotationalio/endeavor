package server_test

import (
	"bytes"
	"encoding/json"
	"image/png"
	"mime/multipart"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/gimlet/auth"
)

// Thumbnails are delivered as image data through the authenticated API instead
// of exposing browser clients to internal blob-store URIs.
func (s *ServerTestSuite) TestV2MediaThumbnailServesImageBytes() {
	// Use a known-good image so the test exercises thumbnail delivery rather than
	// failing during image decoding or thumbnail generation.
	imageData, err := os.ReadFile("../images/testdata/logo.png")
	require.NoError(s.T(), err)

	// Media creation requires a user that exists in the test database; the default
	// suite token has a synthetic subject that cannot own a media record.
	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, storesuite.UserAID)
	token, err := s.Auth.CreateAccessToken(claims)
	require.NoError(s.T(), err)
	s.Token = token

	// Upload through the public API so the test covers blob storage and media
	// metadata setup exactly as the UI does.
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "thumbnail-test.png")
	require.NoError(s.T(), err)
	_, err = part.Write(imageData)
	require.NoError(s.T(), err)
	require.NoError(s.T(), writer.Close())
	response := s.RequestRaw(http.MethodPost, "/v2/media", writer.FormDataContentType(), body.Bytes(), true)
	require.Equal(s.T(), http.StatusCreated, response.Code, response.Body.String())

	var media api.Media
	require.NoError(s.T(), json.Unmarshal(response.Body.Bytes(), &media))

	// The thumbnail URL must return the image bytes directly; the content type and
	// successful decode catch regressions that return an HTML fragment or unsafe URI.
	thumbnail := s.Request(http.MethodGet, "/v2/media/"+media.ID.String()+"/thumbnail", nil)
	require.Equal(s.T(), http.StatusOK, thumbnail.Code, thumbnail.Body.String())
	require.Equal(s.T(), "image/png", thumbnail.Header().Get("Content-Type"))
	_, err = png.Decode(bytes.NewReader(thumbnail.Body.Bytes()))
	require.NoError(s.T(), err)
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
