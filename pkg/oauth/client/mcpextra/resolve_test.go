package mcpextra_test

// MCP discovery tests: synthetic PRM/ASM when well-known URLs return 404.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra"
)

// TestResolveOAuthContext_fallbackNoWellKnown covers older MCP servers that omit metadata documents.
func TestResolveOAuthContext_fallbackNoWellKnown(t *testing.T) {
	// Setup
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	base := strings.TrimSuffix(srv.URL, "/")
	mcpURL := base + "/mcp"

	// Exercise
	octx, err := mcpextra.ResolveOAuthContext(context.Background(), mcpURL, srv.Client())

	// Assert
	require.NoError(t, err)
	require.Equal(t, base, octx.ServiceKey.IssuerURL)
	require.Equal(t, mcpURL, octx.ServiceKey.AppURL)
	require.Equal(t, base+"/authorize", octx.AuthServer.AuthorizationEndpoint)
	require.Equal(t, base+"/token", octx.AuthServer.TokenEndpoint)
	require.Equal(t, base+"/register", octx.AuthServer.RegistrationEndpoint)
}
