package server_test

import "testing"

// TestV2AgentsEndpoints tests all agent endpoints.
func (s *ServerTestSuite) TestV2AgentsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 agent endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2AgentsErrors tests error handling for agent endpoints.
func (s *ServerTestSuite) TestV2AgentsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 agent endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2AgentEndpointTODOPlaceholders(_ *testing.T) {}
