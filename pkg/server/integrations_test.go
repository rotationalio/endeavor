package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	oauthstore "go.rtnl.ai/endeavor/pkg/store/oauth"
	oauthadapter "go.rtnl.ai/endeavor/pkg/store/oauth/adapter"
	oauthtypes "go.rtnl.ai/endeavor/pkg/store/oauth/types"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Ensures the integration status polling interval is correct for each status.
func (s *ServerTestSuite) TestIntegrationStatus() {
	restoreOAuth := server.DisableOAuthForTest(s.Srv)
	defer restoreOAuth()

	tests := []struct {
		name     string
		status   provider.Status
		interval string
	}{
		{name: "Pending", status: provider.StatusPending, interval: "2s"},
		{name: "Initializing", status: provider.StatusInitializing, interval: "2s"},
		{name: "Connected", status: provider.StatusConnected, interval: "16s"},
		{name: "Error", status: provider.StatusError, interval: "64s"},
		{name: "AuthRequired", status: provider.StatusAuthRequired, interval: "64s"},
		{name: "RegRequired", status: provider.StatusRegRequired, interval: "64s"},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			s.Require().NoError(s.DBStore.UpdateIntegrationStatus(
				context.Background(),
				storesuite.IntegrationID,
				tc.status,
			))

			req := httptest.NewRequest(
				http.MethodGet,
				"/tools/"+storesuite.IntegrationID.String()+"/status",
				nil,
			)
			req.Header.Set("Authorization", "Bearer "+s.Token)
			req.Header.Set("HX-Request", "true")
			req.Header.Set("Accept", "text/html")
			rec := httptest.NewRecorder()
			s.Srv.HTTPHandler().ServeHTTP(rec, req)

			s.Equal(http.StatusOK, rec.Code)
			body := rec.Body.String()
			pollerID := `id="integration-status-poll-` + storesuite.IntegrationID.String() + `"`
			s.Equal(1, strings.Count(body, pollerID), "status response must contain exactly one poller")
			s.Contains(body, `hx-trigger="load delay:`+tc.interval+`, integration-refresh-started from:body"`)
			s.Contains(body, `hx-swap="outerHTML"`)
			s.Contains(body, `id="integration-status-content" hx-swap-oob="innerHTML"`)
			s.Contains(body, `id="integration-action-items-`+storesuite.IntegrationID.String()+`" hx-swap-oob="innerHTML"`)
			oauthContentOOB := `id="integration-oauth-content-` + storesuite.IntegrationID.String() + `" hx-swap-oob="innerHTML"`
			// Always OOB-swap OAuth content so pending can become auth_required in
			// the UI; in-progress flows are protected with hx-preserve instead.
			s.Contains(body, oauthContentOOB)
			s.Contains(body, `id="integration-last-refresh-`+storesuite.IntegrationID.String()+`" hx-swap-oob="innerHTML"`)
		})
	}

	s.Run("RejectsNonHTMXRequest", func() {
		rec := s.Request(
			http.MethodGet,
			"/tools/"+storesuite.IntegrationID.String()+"/status",
			nil,
		)
		s.Equal(http.StatusNotAcceptable, rec.Code)
	})

	s.Run("RecentRefreshEmitsSyncEvent", func() {
		integration, err := s.DBStore.RetrieveIntegration(
			context.Background(),
			storesuite.IntegrationID,
		)
		s.Require().NoError(err)
		integration.Status = provider.StatusConnected
		integration.LastRefresh = fields.TimeNow()
		s.Require().NoError(s.DBStore.UpdateIntegration(context.Background(), integration))

		req := httptest.NewRequest(
			http.MethodGet,
			"/tools/"+storesuite.IntegrationID.String()+"/status",
			nil,
		)
		req.Header.Set("Authorization", "Bearer "+s.Token)
		req.Header.Set("HX-Request", "true")
		req.Header.Set("Accept", "text/html")
		rec := httptest.NewRecorder()
		s.Srv.HTTPHandler().ServeHTTP(rec, req)
		s.Equal(http.StatusOK, rec.Code)
		s.Equal("integration-synced", rec.Header().Get("HX-Trigger"))
	})

	s.Run("DetailSyncReloadIsRepeatable", func() {
		rec := s.Request(
			http.MethodGet,
			"/tools/"+storesuite.IntegrationID.String(),
			nil,
		)
		s.Equal(http.StatusOK, rec.Code)
		s.Contains(
			rec.Body.String(),
			`hx-trigger="load, integration-updated from:body, integration-synced from:body"`,
		)
	})
}

// TestIntegrationModalRoutes verifies that each integration modal has an
// explicit route instead of relying on a modal query parameter.
func (s *ServerTestSuite) TestIntegrationModalRoutes() {
	restoreOAuth := server.DisableOAuthForTest(s.Srv)
	defer restoreOAuth()

	integrationID := storesuite.IntegrationID.String()
	tests := []struct {
		name    string
		path    string
		content string
	}{
		{
			name:    "Edit",
			path:    "/v2/integrations/" + integrationID + "/edit",
			content: "Edit Integration",
		},
		{
			name:    "OAuthEdit",
			path:    "/v2/integrations/" + integrationID + "/oauth/edit",
			content: "OAuth client",
		},
		{
			name:    "Delete",
			path:    "/v2/integrations/" + integrationID + "/delete",
			content: `hx-delete="/v2/integrations/` + integrationID + `"`,
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+s.Token)
			req.Header.Set("HX-Request", "true")
			req.Header.Set("Accept", "text/html")
			rec := httptest.NewRecorder()
			s.Srv.HTTPHandler().ServeHTTP(rec, req)

			s.Equal(http.StatusOK, rec.Code)
			s.Contains(rec.Body.String(), tc.content)
		})
	}
}

// Deleting an integration removes its OAuth grant while retaining the reusable
// client registration and preserving the list-page delete event.
func (s *ServerTestSuite) TestDeleteIntegrationRemovesOAuthGrantRetainsClient() {
	// Setup an OAuth client and grant for the integration.
	ctx := context.Background()
	integrationID := storesuite.IntegrationID
	client := oauthstore.ClientRecord{
		ID: ulid.MakeSecure(),
		Key: oauthstore.ClientKey{
			Issuer:       "https://issuer.example",
			ClientID:     "delete-regression-client",
			Registration: oauthtypes.RegistrationTypeManual,
		},
		AuthorizationEndpoint:   "https://issuer.example/authorize",
		TokenEndpoint:           "https://issuer.example/token",
		TokenEndpointAuthMethod: oauth.TokenEndpointAuthMethodNone,
	}
	grant := oauthstore.GrantRecord{
		Key: oauthstore.GrantKey{
			OwnerKind: oauthtypes.OwnerKindIntegration,
			OwnerID:   integrationID,
			Resource:  "https://resource.example",
		},
		OAuthClientID: client.ID,
		GrantType:     oauth.GrantTypeAuthorizationCode,
	}

	s.Require().NoError(s.DBStore.WithTx(ctx, nil, func(tx *store.Txn) error {
		repository := oauthstore.NewRepository(tx.Tx)
		return repository.SaveClientGrant(ctx, client, oauthstore.ClientSecretMaterial{}, grant)
	}))

	// It should be loadable by the OAuth adapter.
	oauthStorage := oauthadapter.New(s.DBStore)
	savedGrant, err := oauthStorage.LoadOwnerGrant(ctx, oauthtypes.OwnerKindIntegration, integrationID)
	s.Require().NoError(err)
	s.Require().Equal(grant.Key, savedGrant.Key)

	// Request deletion of the integration.
	req := httptest.NewRequest(http.MethodDelete, "/v2/integrations/"+integrationID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	req.Header.Set(csrf.HeaderSecFetchSite, "same-origin")
	req.Header.Set("HX-Request", "true")
	req.Header.Set("HX-Current-URL", "/tools")
	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)

	s.Equal(http.StatusNoContent, rec.Code, rec.Body.String())
	s.Equal("integration-deleted", rec.Header().Get("HX-Trigger"))

	// The grant should no longer be loadable by the OAuth adapter.
	_, err = oauthStorage.LoadOwnerGrant(ctx, oauthtypes.OwnerKindIntegration, integrationID)
	s.Require().ErrorIs(err, errors.ErrNotFound)
	_, err = oauthStorage.LoadClientByID(ctx, client.ID)
	s.Require().NoError(err)
}

// TestV2IntegrationsEndpoints tests integration and OAuth endpoints.
func (s *ServerTestSuite) TestV2IntegrationsEndpoints() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 integration endpoint coverage (create, retrieve, list, update, delete, refresh, options, card, and OAuth)")
}

// TestV2IntegrationsErrors tests error handling for integration and OAuth endpoints.
func (s *ServerTestSuite) TestV2IntegrationsErrors() {
	// TODO: redo testing
	s.T().Skip("TODO: add API v2 integration endpoint error coverage (validation, db conflicts, malformed IDs, invalid JSON, not found, and unavailable OAuth gateway)")
}

// TODO: remove this once testing is complete
// Ensure go test does not treat this file as empty of runnable symbols when suite filters vary.
func TestV2IntegrationEndpointTODOPlaceholders(_ *testing.T) {}
