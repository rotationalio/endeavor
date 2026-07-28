package server_test

import "testing"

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
