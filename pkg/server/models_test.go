package server_test

import "testing"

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
