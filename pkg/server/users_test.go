package server_test

import "testing"

// TestV2UsersEndpoints tests all user endpoints.
func (s *ServerTestSuite) TestV2UsersEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 user endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2UsersErrors tests error handling for user endpoints.
func (s *ServerTestSuite) TestV2UsersErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 user endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2UserEndpointTODOPlaceholders(_ *testing.T) {}
