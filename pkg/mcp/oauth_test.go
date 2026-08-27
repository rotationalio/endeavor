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
	"go.rtnl.ai/endeavor/pkg/oauth"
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

// A known OAuth integration must preserve an authorization-required failure
// instead of falling back to anonymous discovery and dynamic registration.
func TestGatewayDiscoverCatalogDoesNotRegisterKnownOAuthIntegration(t *testing.T) {
	server := newProtectedMCPTestServer(t)
	integration := oauthTestIntegration(server.URL)
	integration.AuthType = auth.TypeOAuth2Token
	storage := newOAuthTestStorage()
	manager := &oauthTestManager{
		clientErr: errors.ErrOAuthTokenRequired,
	}
	gateway := &Gateway{
		storage: storage,
		oauth:   manager,
	}

	snapshot, err := gateway.discoverCatalog(context.Background(), integration)

	require.ErrorIs(t, err, ErrOAuthRequired)
	require.Nil(t, snapshot)
	require.Equal(t, 1, manager.clientCalls)
	require.Zero(t, manager.configureCalls)
}

// A rejected dynamic registration still persists the OAuth classification so
// the refresh status can require manual registration.
func TestGatewayDiscoverCatalogRecordsRegistrationRequired(t *testing.T) {
	server := newProtectedMCPTestServer(t)
	integration := oauthTestIntegration(server.URL)
	storage := newOAuthTestStorage()
	manager := &oauthTestManager{
		configureErr: fmt.Errorf("register client: %w", errors.ErrOAuthRegistrationRequired),
	}
	gateway := &Gateway{storage: storage, oauth: manager}

	snapshot, err := gateway.discoverCatalog(context.Background(), integration)

	require.Nil(t, snapshot)
	require.ErrorIs(t, err, errors.ErrOAuthRegistrationRequired)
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

// Manual credentials are combined with issuer, resource, and scopes derived
// from the protected endpoint rather than accepting those details from a user.
func TestGatewayConfiguresManualOAuthFromProtectedResource(t *testing.T) {
	// Arrange a protected MCP integration and a manager that records configure
	// input without performing provider discovery.
	server := newProtectedMCPTestServer(t)
	integration := oauthTestIntegration(server.URL)
	storage := newOAuthTestStorage()
	storage.integration = integration
	manager := &oauthTestManager{}
	gateway := &Gateway{
		storage:     storage,
		oauth:       manager,
		redirectURL: "https://endeavor.example.com" + OAuthCallbackPath,
	}
	credentials := oauth.ClientCredentials{
		ClientID:     "manual-client",
		ClientSecret: "manual-secret",
	}

	// Configure the explicit identity while probing all provider-owned values.
	err := gateway.configureIntegrationOAuth(context.Background(), integration.ID, &credentials)

	// The manager receives manual credentials and server-derived configuration,
	// and the integration is classified as OAuth-backed.
	require.NoError(t, err)
	require.Equal(t, 1, manager.configureCalls)
	require.Equal(t, oauth.RegistrationTypeManual, manager.config.Registration)
	require.Equal(t, credentials, *manager.config.Credentials)
	require.Equal(t, server.URL, manager.config.Resource)
	require.Equal(t, "https://endeavor.example.com"+OAuthCallbackPath, manager.config.RedirectURL)
	require.NotEmpty(t, manager.config.Issuer)
	require.Equal(t, auth.TypeOAuth2Token, storage.authType)
}

// An empty OAuth client selection configures dynamic registration instead of
// requiring a manual client ID.
func TestGatewayConfiguresDynamicOAuthWithoutCredentials(t *testing.T) {
	server := newProtectedMCPTestServer(t)
	integration := oauthTestIntegration(server.URL)
	storage := newOAuthTestStorage()
	storage.integration = integration
	manager := &oauthTestManager{}
	gateway := &Gateway{
		storage:     storage,
		oauth:       manager,
		redirectURL: "https://endeavor.example.com" + OAuthCallbackPath,
	}

	err := gateway.configureIntegrationOAuth(context.Background(), integration.ID, nil)

	require.NoError(t, err)
	require.Equal(t, 1, manager.configureCalls)
	require.Equal(t, oauth.RegistrationTypeDynamic, manager.config.Registration)
	require.Nil(t, manager.config.Credentials)
	require.Equal(t, auth.TypeOAuth2Token, storage.authType)
}

// A manual OAuth update returns a typed configuration error when the remote
// server responds with 401 but does not advertise protected-resource metadata.
func TestGatewayManualOAuthRequiresProtectedResourceMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)

	integration := oauthTestIntegration(server.URL)
	storage := newOAuthTestStorage()
	storage.integration = integration
	manager := &oauthTestManager{}
	gateway := &Gateway{storage: storage, oauth: manager}

	err := gateway.configureIntegrationOAuth(context.Background(), integration.ID, &oauth.ClientCredentials{
		ClientID: "manual-client",
	})

	require.ErrorIs(t, err, ErrOAuthMetadataMissing)
	require.Zero(t, manager.configureCalls)
	require.Equal(t, auth.TypeUnknown, storage.authType)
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
