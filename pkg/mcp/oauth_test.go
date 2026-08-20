package mcp

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
)

// A persisted OAuth auth type skips another anonymous probe and DCR attempt on
// the next discovery.
func TestGatewayDiscoverCatalogPersistsOAuthBootstrap(t *testing.T) {
	server := newProtectedMCPTestServer(t)
	integration := oauthTestIntegration(server.URL)
	storage := newOAuthTestStorage()
	manager := &oauthTestManager{client: bearerClient(server.Client(), "access-token")}
	gateway := &Gateway{
		storage:     storage,
		oauth:       manager,
		redirectURL: "https://endeavor.example.com" + OAuthCallbackPath,
	}

	snapshot, err := gateway.discoverCatalog(context.Background(), integration)
	require.ErrorIs(t, err, ErrOAuthRequired)
	require.Nil(t, snapshot)
	require.Equal(t, auth.TypeOAuth2Token, storage.authType)
	require.Equal(t, 1, manager.configureCalls)
	require.Zero(t, manager.clientCalls)
	require.Equal(t, server.URL, manager.config.Resource)
	require.Equal(t, "https://endeavor.example.com"+OAuthCallbackPath, manager.config.RedirectURL)

	integration.AuthType = storage.authType
	snapshot, err = gateway.discoverCatalog(context.Background(), integration)
	require.NoError(t, err)
	require.Len(t, snapshot.Tools, 1)
	require.Equal(t, "calculate", snapshot.Tools[0].Name)
	require.Equal(t, 1, manager.configureCalls)
	require.Equal(t, 1, manager.clientCalls)
}

// A rejected dynamic registration still persists the OAuth classification so
// the refresh status can require manual registration.
func TestGatewayDiscoverCatalogRecordsRegistrationRequired(t *testing.T) {
	server := newProtectedMCPTestServer(t)
	integration := oauthTestIntegration(server.URL)
	storage := newOAuthTestStorage()
	manager := &oauthTestManager{
		configureErr: fmt.Errorf("register client: %w", errors.ErrOAuthDynamicRegistration),
	}
	gateway := &Gateway{storage: storage, oauth: manager}

	snapshot, err := gateway.discoverCatalog(context.Background(), integration)

	require.Nil(t, snapshot)
	require.ErrorIs(t, err, errors.ErrOAuthDynamicRegistration)
	require.Equal(t, auth.TypeOAuth2Token, storage.authType)
	require.Equal(t, types.StatusRegRequired, integrationStatus(err))
	require.Equal(t, 1, manager.configureCalls)
	require.Equal(t, 0, manager.clientCalls)

	integration.AuthType = storage.authType
	_, err = gateway.discoverCatalog(context.Background(), integration)
	require.Error(t, err)
	require.Equal(t, 1, manager.configureCalls)
	require.Equal(t, 1, manager.clientCalls)
}

// A non-OAuth authorization failure remains an MCP error and does not classify
// the integration as OAuth-backed.
func TestGatewayDiscoverCatalogPreservesNonOAuthFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="MCP"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)
	integration := oauthTestIntegration(server.URL)
	storage := newOAuthTestStorage()
	manager := &oauthTestManager{}
	gateway := &Gateway{storage: storage, oauth: manager}

	snapshot, err := gateway.discoverCatalog(context.Background(), integration)

	require.Error(t, err)
	require.Nil(t, snapshot)
	require.Equal(t, auth.TypeUnknown, storage.authType)
	require.Zero(t, manager.configureCalls)
}
