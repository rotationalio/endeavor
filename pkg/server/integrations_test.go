package server_test

import "testing"

// TestV2IntegrationsEndpoints tests integration and OAuth endpoints.
func (s *ServerTestSuite) TestV2IntegrationsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 integration endpoint coverage (create, retrieve, list, update, delete, refresh, options, card, and OAuth)")
}

// TestV2IntegrationsErrors tests error handling for integration and OAuth endpoints.
func (s *ServerTestSuite) TestV2IntegrationsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 integration endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found, and unavailable OAuth gateway)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2IntegrationEndpointTODOPlaceholders(_ *testing.T) {}
