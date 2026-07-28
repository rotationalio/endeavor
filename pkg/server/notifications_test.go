package server_test

import "testing"

// TestV2NotificationsEndpoints tests all notification endpoints.
func (s *ServerTestSuite) TestV2NotificationsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 notification endpoint coverage (create, retrieve, list, update, delete, and any other endpoints)")
}

// TestV2NotificationsErrors tests error handling for notification endpoints.
func (s *ServerTestSuite) TestV2NotificationsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 notification endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2NotificationEndpointTODOPlaceholders(_ *testing.T) {}
