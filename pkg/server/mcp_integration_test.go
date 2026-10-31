package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	mcpclient "go.rtnl.ai/endeavor/pkg/mcp"
	mcptools "go.rtnl.ai/endeavor/pkg/server/mcp/tools"

	"go.rtnl.ai/ulid"
)

// Confirms a bearer-token MCP client can connect through the CSRF exception.
func (s *ServerTestSuite) TestMCPClientBearerTokenCSRFException() {
	// Unauthenticated request should be rejected.
	s.T().Run("Unauthenticated", func(t *testing.T) {
		unauthenticated := s.RequestUnauth(http.MethodPost, "/mcp", nil)
		require.Equal(t, http.StatusUnauthorized, unauthenticated.Code)
	})

	// Authenticated list tools should be accepted using an MCP client from the
	// client package.
	s.T().Run("Authenticated", func(t *testing.T) {
		httpClient := &http.Client{Transport: bearerTransport{
			token: s.Token,
			base:  http.DefaultTransport,
		}}
		client, err := mcpclient.NewClient(context.Background(), mcpclient.ConnectionConfig{
			IntegrationID: ulid.Make(),
			Endpoint:      s.HTTPServer.URL + "/mcp",
		}, httpClient)
		require.NoError(t, err)

		listedTools, err := client.ListTools(context.Background())
		require.NoError(t, err)
		toolNames := make([]mcptools.Name, 0, len(listedTools))
		for _, tool := range listedTools {
			toolNames = append(toolNames, mcptools.Name(tool.Name))
		}
		require.ElementsMatch(t, mcptools.Names(), toolNames)

		// Connect to the generic endpoint and check help and dispatch over the same API.
		apiClient, err := mcpclient.NewClient(context.Background(), mcpclient.ConnectionConfig{
			IntegrationID: ulid.Make(),
			Endpoint:      s.HTTPServer.URL + "/mcp/api",
		}, httpClient)
		require.NoError(t, err)
		apiTools, err := apiClient.ListTools(context.Background())
		require.NoError(t, err)
		require.Len(t, apiTools, 2)
		require.ElementsMatch(t, []string{"tool_call", "tool_help"}, []string{apiTools[0].Name, apiTools[1].Name})

		help, err := apiClient.CallTool(context.Background(), "tool_help", json.RawMessage(`{}`))
		require.NoError(t, err)
		require.False(t, help.IsError)
		called, err := apiClient.CallTool(context.Background(), "tool_call", json.RawMessage(`{"tool":"list_agents","input":{"page_size":1}}`))
		require.NoError(t, err)
		callMessage := ""
		if len(called.Content) > 0 {
			if text, ok := called.Content[0].(*sdk.TextContent); ok {
				callMessage = text.Text
			}
		}
		require.False(t, called.IsError, "tool_call error: %s", callMessage)
	})
}

// Adds a bearer token to outbound requests for authenticated integration checks.
type bearerTransport struct {
	token string
	base  http.RoundTripper
}

// Clones each request, adds its authorization header, and delegates transport.
func (t bearerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	cloned := request.Clone(request.Context())
	cloned.Header = request.Header.Clone()
	if cloned.Header == nil {
		cloned.Header = make(http.Header)
	}
	cloned.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(cloned)
}
