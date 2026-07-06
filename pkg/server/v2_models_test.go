package server_test

import "testing"

// TestV2ModelsEndpoints tests all model endpoints.
func (s *v2APISuite) TestV2ModelsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 model endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2ModelsErrors tests error handling for model endpoints.
func (s *v2APISuite) TestV2ModelsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 model endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2ModelEndpointTODOPlaceholders(_ *testing.T) {}
