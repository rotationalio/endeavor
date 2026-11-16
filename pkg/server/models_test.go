package server_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
)

// Checks that a stored model appears in the HTTP collection response.
func (s *ServerTestSuite) TestListModels() {
	// Add a model and request the public list.
	ctx := s.Context()
	model := storesuite.NewModel()
	s.Require().NoError(s.DBStore.CreateModel(ctx, model))

	path := "/v2/models?page_size=1000"
	// Verify the HTTP response contains the stored model.
	response := s.Request(http.MethodGet, path, nil)
	require.Equal(s.T(), http.StatusOK, response.Code)

	// Find the fixture in the returned public catalog.
	var result api.ModelList
	s.DecodeJSON(response, &result)
	found := false
	for _, listed := range result.Models {
		if listed.ID == model.ID {
			found = true
			break
		}
	}
	require.True(s.T(), found)
}

// TestV2ModelsEndpoints tests all model endpoints.
func (s *ServerTestSuite) TestV2ModelsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 model endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2ModelsErrors tests error handling for model endpoints.
func (s *ServerTestSuite) TestV2ModelsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 model endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TestV2ModelsUnrestrictedOnly ensures that only unrestricted models are returned.
func (s *ServerTestSuite) TestV2ModelsUnrestrictedOnly() {
	// TODO: add test coverage
	s.T().Skip("TODO: add API v2 model endpoint unrestricted only list coverage")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2ModelEndpointTODOPlaceholders(_ *testing.T) {}
