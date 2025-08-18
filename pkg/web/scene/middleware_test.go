package scene_test

import "testing"

func TestMiddleware(t *testing.T) {
	// For all, assert that SessionCookie and SessionCookieDomain are set on the gin context
	// Test cookie doesn't exist
	// Test cookie isn't parseable
	// Test cookie contains valid session
}

func TestGetSessionCookie(t *testing.T) {
	// Test cookie doesn't exist
	// Test cookie empty string
	// Test cookie not base64
	// Test cookie not base64 json
	// Test valid cookie
}

func TestSetSessionCookie(t *testing.T) {
	// Set cookie and check http response
}

func TestClearSessionCookie(t *testing.T) {
	// Clear cookie and check http response
}
