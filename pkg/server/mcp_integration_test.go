package server_test

import (
	"context"
	"net/http"

	"github.com/stretchr/testify/require"
	mcpclient "go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/ulid"
)

// Confirms a bearer-token MCP client can connect through the CSRF exception.
func (s *ServerTestSuite) TestMCPClientBearerTokenCSRFException() {
	s.T().Cleanup(func() {
		s.RequestRaw(http.MethodPatch, "/mcp/config", "application/json", []byte(`{"enabled":false,"allow_writes":false}`), true)
	})
	require.Equal(s.T(), http.StatusOK, s.RequestRaw(
		http.MethodPatch,
		"/mcp/config",
		"application/json",
		[]byte(`{"enabled":true,"allow_writes":true}`),
		true,
	).Code)

	// Unauthenticated request should be rejected.
	unauthenticated := s.RequestUnauth(http.MethodPost, "/mcp", nil)
	require.Equal(s.T(), http.StatusUnauthorized, unauthenticated.Code)

	// Authenticated list tools should be accepted using an MCP client from the
	// client package.
	httpClient := &http.Client{Transport: bearerTransport{
		token: s.Token,
		base:  http.DefaultTransport,
	}}
	client, err := mcpclient.NewClient(context.Background(), mcpclient.ConnectionConfig{
		IntegrationID: ulid.Make(),
		Endpoint:      s.HTTPServer.URL + "/mcp",
	}, httpClient)
	require.NoError(s.T(), err)

	tools, err := client.ListTools(context.Background())
	require.NoError(s.T(), err)
	require.Len(s.T(), tools, 1)
	require.Equal(s.T(), "create_agent", tools[0].Name)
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
