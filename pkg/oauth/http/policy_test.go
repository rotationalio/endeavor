package oauthhttp

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// Verifies that HTTPS is globally accepted, HTTP depends on trusted local
// origin configuration, and unsupported schemes are always rejected.
func TestPolicySchemeRules(t *testing.T) {
	// A loopback deployment may contact HTTP services while still allowing all
	// HTTPS destinations.
	local := New("http://127.0.0.1:8000")
	require.NoError(t, local.Validate("http://mcp.internal/oauth"))
	require.NoError(t, local.Validate("https://10.0.0.5/oauth"))

	// A remotely hosted deployment must use HTTPS, including for loopback or
	// private destinations.
	remote := New("https://endeavor.example")
	require.NoError(t, remote.Validate("https://127.0.0.1/oauth"))
	require.Error(t, remote.Validate("http://mcp.example/oauth"))
	require.Error(t, remote.Validate("file:///tmp/oauth"))
}

// Verifies that metadata and registration consumers cannot read beyond the
// fixed OAuth response limit.
func TestPolicyBoundsResponseBodies(t *testing.T) {
	// Return one byte more than the configured limit without requiring a real
	// network server.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, ResponseLimit+1))
	}))
	t.Cleanup(server.Close)
	client := New("http://localhost").ProtocolClient()
	response, err := client.Get(server.URL)
	require.NoError(t, err)
	defer response.Body.Close()

	// Reading through the wrapped body must stop with the stable size error.
	_, err = io.ReadAll(response.Body)
	require.True(t, errors.Is(err, ErrResponseTooLarge))
}
