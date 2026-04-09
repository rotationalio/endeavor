//go:build integration_mcp

package mcp_test

// Opt-in live MCP OAuth discovery smoke test against a public MCP HTTPS endpoint.
//
// NOTE: this test only exercises live discovery against a public HTTPS MCP URL.
// End-to-end OAuth + MCP (mock IdP and streamable server) is in oauth_e2e_test.go
// (default `go test`, no build tag). Manual browser login still requires a running server.
//
// Env:
//   - ENDEAVOR_MCP_INTEGRATION_TEST_URL — MCP HTTPS endpoint (default https://mcp.notion.com/mcp)
//
// Optional .env in repo root via godotenv (same pattern as OpenRouter integration tests).
//
//	go test -tags=integration_mcp -v ./pkg/mcp/...
//
// Do not run in CI by default.

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/mcp"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra"
)

// exampleOAuthOrigin is a stable placeholder for redirect_uri construction checks only (no callback is performed).
const exampleOAuthOrigin = "https://example.com"

// TestNotionOAuthDiscovery tests the OAuth discovery flow against the Notion MCP HTTPS endpoint.
//
// NOTE: this test only exercises live discovery against a public HTTPS MCP URL.
// End-to-end OAuth + MCP (mock IdP and streamable server) is in oauth_e2e_test.go
// (default `go test`, no build tag). Manual browser login still requires a running server.
func TestNotionOAuthDiscovery(t *testing.T) {
	// Setup — optional .env, endpoint from env or Notion default, HTTP client with bounded timeouts.
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	_ = godotenv.Load()

	endpoint := strings.TrimSpace(os.Getenv("ENDEAVOR_MCP_INTEGRATION_TEST_URL"))
	if endpoint == "" {
		endpoint = "https://mcp.notion.com/mcp"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	httpClient := &http.Client{Timeout: 45 * time.Second}

	// Exercise — live HTTPS discovery only (no token exchange, no MCP session).
	octx, err := mcpextra.ResolveOAuthContext(ctx, endpoint, httpClient)
	require.NoError(t, err)
	require.NotEmpty(t, octx.ServiceKey.IssuerURL)
	require.NotEmpty(t, octx.ServiceKey.AppURL)
	t.Logf("oauth context: %+v", octx)

	// Assert — redirect_uri built with [mcp.IntegrationOAuthCallbackPath] is a valid URL fragment for the app’s callback route.
	redirect, err := oauthclient.RedirectURL(exampleOAuthOrigin, mcp.IntegrationOAuthCallbackPath)
	require.NoError(t, err)
	require.Contains(t, redirect, mcp.IntegrationOAuthCallbackPath)
}
