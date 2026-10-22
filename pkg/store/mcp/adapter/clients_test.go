package adapter_test

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mcp/adapter"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/ulid"
)

// Confirms protected integrations use their OAuth-owned HTTP client for tool calls.
func TestToolClientFactoryUsesOAuthClientForProtectedIntegration(t *testing.T) {
	mcpServer := sdk.NewServer(&sdk.Implementation{Name: "adapter-test", Version: "1.0.0"}, nil)
	mcpServer.AddTool(&sdk.Tool{Name: "search", InputSchema: map[string]any{"type": "object"}}, func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "authorized"}}}, nil
	})
	handler := sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return mcpServer }, &sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	remote := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(remote.Close)

	st, backend, err := store.OpenMock("mock:///oauth-tool-client")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })
	integrationID := ulid.Make()
	integration := &models.Integration{
		Endpoint: sql.NullString{String: remote.URL, Valid: true},
		AuthType: auth.TypeOAuth2Token,
	}
	integration.ID = integrationID
	backend.OnRetrieveIntegration = func(id ulid.ULID) (*models.Integration, error) {
		require.Equal(t, integrationID, id)
		return integration, nil
	}

	oauthFactory := &testOAuthHTTPClientFactory{
		client: &http.Client{Transport: bearerRoundTripper{token: "test-token", base: http.DefaultTransport}},
	}
	storage := adapter.New(st)
	factory, err := adapter.NewToolClients(storage, oauthFactory)
	require.NoError(t, err)
	client, err := factory.NewToolClient(context.Background(), mcp.ServerID(integrationID))
	require.NoError(t, err)

	result, err := client.ExecuteTool(context.Background(), "search", []byte(`{}`))

	require.NoError(t, err)
	require.Equal(t, []string{"authorized"}, result.Text)
	require.Equal(t, oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: integrationID}, oauthFactory.owner)
	require.Equal(t, 1, oauthFactory.calls)
}

type testOAuthHTTPClientFactory struct {
	client *http.Client
	owner  oauth.Owner
	calls  int
}

func (f *testOAuthHTTPClientFactory) HTTPClient(_ context.Context, owner oauth.Owner) (*http.Client, error) {
	f.calls++
	f.owner = owner
	return f.client, nil
}

type bearerRoundTripper struct {
	token string
	base  http.RoundTripper
}

func (t bearerRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	cloned := request.Clone(request.Context())
	cloned.Header = request.Header.Clone()
	cloned.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(cloned)
}
