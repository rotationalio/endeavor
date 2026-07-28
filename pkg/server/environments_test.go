package server_test

import "testing"

// TestV2EnvironmentsEndpoints tests all environment endpoints.
func (s *ServerTestSuite) TestV2EnvironmentsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 environment endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2EnvironmentsErrors tests error handling for environment endpoints.
func (s *ServerTestSuite) TestV2EnvironmentsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 environment endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2EnvironmentEndpointTODOPlaceholders(_ *testing.T) {}
