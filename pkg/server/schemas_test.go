package server_test

import "testing"

// TestV2SchemasEndpoints tests all schema endpoints.
func (s *ServerTestSuite) TestV2SchemasEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 schema endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2SchemasErrors tests error handling for schema endpoints.
func (s *ServerTestSuite) TestV2SchemasErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 schema endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2SchemaEndpointTODOPlaceholders(_ *testing.T) {}
