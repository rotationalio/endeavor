package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/endeavor/pkg/oauth"
	store "go.rtnl.ai/endeavor/pkg/store/mcp"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// MCP Test Servers
//=============================================================================

// Starts a stateless server with the standard test implementation metadata.
func newMCPTestServer(t *testing.T, configure func(*sdk.Server)) *httptest.Server {
	t.Helper()
	return newMCPTestServerWithOptions(t, &sdk.ServerOptions{
		Instructions: "Use the test capabilities.",
	}, configure)
}

// Starts a stateless server with custom implementation options.
func newMCPTestServerWithOptions(t *testing.T, options *sdk.ServerOptions, configure func(*sdk.Server)) *httptest.Server {
	t.Helper()
	server := sdk.NewServer(&sdk.Implementation{
		Name:    "test-mcp-server",
		Title:   "Test MCP Server",
		Version: "1.0.0",
	}, options)
	if configure != nil {
		configure(server)
	}
	handler := sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return server },
		&sdk.StreamableHTTPOptions{
			Stateless:    true,
			JSONResponse: true,
		},
	)
	testServer := httptest.NewServer(handler)
	t.Cleanup(testServer.Close)
	return testServer
}

// Starts a stateless tool server that advertises OAuth until the caller sends
// the test Bearer token.
func newProtectedMCPTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	mcpServer := sdk.NewServer(&sdk.Implementation{
		Name:    "protected-test-server",
		Version: "1.0.0",
	}, nil)
	mcpServer.AddTool(
		&sdk.Tool{Name: "calculate", InputSchema: map[string]any{"type": "object"}},
		func(context.Context, *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			return &sdk.CallToolResult{Content: []sdk.Content{
				&sdk.TextContent{Text: "42"},
			}}, nil
		},
	)
	mcpHandler := sdk.NewStreamableHTTPHandler(
		func(*http.Request) *sdk.Server { return mcpServer },
		&sdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	)

	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/.well-known/oauth-protected-resource" {
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(oauthex.ProtectedResourceMetadata{
				Resource:             server.URL,
				AuthorizationServers: []string{server.URL + "/issuer"},
			}))
			return
		}
		if r.Header.Get("Authorization") != "Bearer access-token" {
			w.Header().Set("WWW-Authenticate", fmt.Sprintf(
				`Bearer resource_metadata=%q, scope="tools.read"`,
				server.URL+"/.well-known/oauth-protected-resource",
			))
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mcpHandler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

// Returns a copy of the client that sends the test Bearer token.
func bearerClient(base *http.Client, token string) *http.Client {
	client := *base
	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	client.Transport = bearerTransport{base: transport, token: token}
	return &client
}

type bearerTransport struct {
	base  http.RoundTripper
	token string
}

func (t bearerTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	request = request.Clone(request.Context())
	request.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(request)
}

//=============================================================================
// OAuth Test Manager
//=============================================================================

// Flow manager fake that records calls and returns configured results.
type oauthTestManager struct {
	client         *http.Client
	config         oauth.ClientConfig
	configureErr   error
	configureCalls int
	clientCalls    int
}

func (m *oauthTestManager) Configure(_ context.Context, _ oauth.Owner, config oauth.ClientConfig) error {
	m.configureCalls++
	m.config = config
	return m.configureErr
}

func (m *oauthTestManager) HTTPClient(context.Context, oauth.Owner, string) (*http.Client, error) {
	m.clientCalls++
	return m.client, nil
}

// Wraps the supplied client with the production challenge observer.
func (m *oauthTestManager) NewProtectedResourceProbe(client *http.Client) *oauth.ProtectedResourceProbe {
	return oauth.NewProtectedResourceProbe(client)
}

//=============================================================================
// OAuth Test Storage
//=============================================================================

// In-memory storage fake that records the integration auth type.
type oauthTestStorage struct {
	*resolverStorage
	authType    auth.Type
	integration *models.Integration
}

func newOAuthTestStorage() *oauthTestStorage {
	return &oauthTestStorage{resolverStorage: &resolverStorage{}}
}

func (s *oauthTestStorage) SetIntegrationAuthType(_ context.Context, _ ulid.ULID, authType auth.Type) error {
	s.authType = authType
	return nil
}

// Returns the integration used by manual OAuth configuration tests.
func (s *oauthTestStorage) RetrieveIntegration(context.Context, ulid.ULID) (*models.Integration, error) {
	return s.integration, nil
}

//=============================================================================
// OAuth Test Integration
//=============================================================================

// Build an integration with an endpoint and no known auth type.
func oauthTestIntegration(endpoint string) *models.Integration {
	integration := &models.Integration{
		Endpoint: sql.NullString{String: endpoint, Valid: true},
		AuthType: auth.TypeUnknown,
	}
	integration.ID = ulid.MakeSecure()
	return integration
}

//=============================================================================
// Resolver Storage Double
//=============================================================================

// resolverStorage provides a persisted capability selection to resolver tests.
type resolverStorage struct {
	selection store.Selection
	scope     store.ScopeRef
}

var _ store.Storage = (*resolverStorage)(nil)

// LoadCatalog returns an empty catalog because resolver tests do not refresh data.
func (s *resolverStorage) LoadCatalog(context.Context, ulid.ULID) (catalog.Snapshot, error) {
	return catalog.Snapshot{}, nil
}

// ApplyCatalog accepts no-op plans because resolver tests do not refresh data.
func (s *resolverStorage) ApplyCatalog(context.Context, ulid.ULID, catalog.Plan) error {
	return nil
}

// RetrieveIntegration returns no row because resolver tests use LoadSelection.
func (s *resolverStorage) RetrieveIntegration(context.Context, ulid.ULID) (*models.Integration, error) {
	return nil, nil
}

// ListIntegrations returns no rows because resolver tests do not schedule refreshes.
func (s *resolverStorage) ListIntegrations(context.Context) ([]*models.Integration, error) {
	return nil, nil
}

// SetIntegrationAuthType accepts auth-state changes because resolver tests do
// not bootstrap integration connections.
func (s *resolverStorage) SetIntegrationAuthType(context.Context, ulid.ULID, auth.Type) error {
	return nil
}

// SetIntegrationStatus accepts status changes because resolver tests do not refresh data.
func (s *resolverStorage) SetIntegrationStatus(context.Context, ulid.ULID, types.Status) error {
	return nil
}

// LoadSelection returns the configured persisted capability selection.
func (s *resolverStorage) LoadSelection(_ context.Context, scope store.ScopeRef) (store.Selection, error) {
	s.scope = scope
	return s.selection, nil
}

//=============================================================================
// Application Path Storage Double
//=============================================================================

// Retains one refreshed catalog and exposes a selected tool to the resolver.
type applicationStorage struct {
	resolverStorage
	integration *models.Integration
	catalog     catalog.Snapshot
}

func newApplicationStorage(integration *models.Integration) *applicationStorage {
	return &applicationStorage{integration: integration}
}

func (s *applicationStorage) LoadCatalog(context.Context, ulid.ULID) (catalog.Snapshot, error) {
	return s.catalog, nil
}

func (s *applicationStorage) ApplyCatalog(_ context.Context, integrationID ulid.ULID, plan catalog.Plan) error {
	if s.integration == nil || s.integration.ID != integrationID {
		return fmt.Errorf("test integration %s does not exist", integrationID)
	}

	s.catalog.Integration = plan.Integration
	for _, tool := range plan.Tools.Create {
		if tool.State.ID.IsZero() {
			tool.State.ID = ulid.MakeSecure()
		}
		s.catalog.Tools = append(s.catalog.Tools, tool)
	}

	if s.integration.AuthType == auth.TypeUnknown {
		s.integration.AuthType = auth.TypeNone
	}
	s.integration.Status = types.StatusConnected
	return nil
}

func (s *applicationStorage) RetrieveIntegration(_ context.Context, id ulid.ULID) (*models.Integration, error) {
	if s.integration != nil && s.integration.ID == id {
		return s.integration, nil
	}
	return nil, nil
}

func (s *applicationStorage) SetIntegrationAuthType(_ context.Context, id ulid.ULID, authType auth.Type) error {
	if s.integration == nil || s.integration.ID != id {
		return fmt.Errorf("test integration %s does not exist", id)
	}
	s.integration.AuthType = authType
	return nil
}

func (s *applicationStorage) SetIntegrationStatus(_ context.Context, id ulid.ULID, status types.Status) error {
	if s.integration == nil || s.integration.ID != id {
		return fmt.Errorf("test integration %s does not exist", id)
	}
	s.integration.Status = status
	return nil
}

func (s *applicationStorage) selectTool(experimentID ulid.ULID, name string) error {
	for _, tool := range s.catalog.Tools {
		if tool.Name != name {
			continue
		}

		stored := &models.MCPTool{
			IntegrationID: s.integration.ID,
			Name:          tool.Name,
			Description:   sql.NullString{String: tool.Description, Valid: tool.Description != ""},
		}
		stored.ID = tool.State.ID

		if len(tool.InputSchema) > 0 {
			stored.InputSchema = &models.Schema{
				Data: sql.NullString{String: string(tool.InputSchema), Valid: true},
			}
		}

		s.selection = store.Selection{
			Integrations: []*models.Integration{s.integration},
			Tools:        []*models.MCPTool{stored},
		}
		return nil
	}
	return fmt.Errorf("test tool %q does not exist for experiment %s", name, experimentID)
}

//=============================================================================
// Resolver OAuth Client Double
//=============================================================================

// resolverOAuthClient records the owner and resource requested by the resolver.
type resolverOAuthClient struct {
	client   *http.Client
	owner    oauth.Owner
	resource string
	err      error
}

var _ OAuthHTTPClientFactory = (*resolverOAuthClient)(nil)

// HTTPClient returns the configured client and records its durable grant lookup.
func (c *resolverOAuthClient) HTTPClient(_ context.Context, owner oauth.Owner, resource string) (*http.Client, error) {
	c.owner = owner
	c.resource = resource
	return c.client, c.err
}
