package server_test

import (
	"testing"
)

// TestV2ProvidersEndpoints tests all provider endpoints.
func (s *ServerTestSuite) TestV2ProvidersEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 provider endpoint coverage (create, retrieve, list, update, delete, update status, and any other endpoints)")
}

// TestV2ProvidersErrors tests error handling for provider endpoints.
func (s *ServerTestSuite) TestV2ProvidersErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 provider endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found, invalid update status values)")
}

// TestV2ProviderModelsUnrestrictedOnly ensures that only unrestricted models are returned when provider scope is used.
func (s *ServerTestSuite) TestV2ProviderModelsUnrestrictedOnly() {
	// TODO: add test coverage
	s.T().Skip("TODO: add API v2 provider endpoint unrestricted only model list coverage")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2ProviderEndpointTODOPlaceholders(_ *testing.T) {}
