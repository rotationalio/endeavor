package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/server"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
)

// Ensures the integration status polling interval is correct for each status.
func (s *ServerTestSuite) TestIntegrationStatus() {
	restoreOAuth := server.DisableOAuthForTest(s.Srv)
	defer restoreOAuth()

	tests := []struct {
		name     string
		status   types.Status
		interval string
	}{
		{name: "Pending", status: types.StatusPending, interval: "2s"},
		{name: "Initializing", status: types.StatusInitializing, interval: "2s"},
		{name: "Connected", status: types.StatusConnected, interval: "16s"},
		{name: "Error", status: types.StatusError, interval: "64s"},
		{name: "AuthRequired", status: types.StatusAuthRequired, interval: "64s"},
		{name: "RegRequired", status: types.StatusRegRequired, interval: "64s"},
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
			s.Contains(body, `hx-trigger="load delay:`+tc.interval+`"`)
			s.Contains(body, `hx-swap="outerHTML"`)
			s.Contains(body, `id="integration-status-content" hx-swap-oob="innerHTML"`)
			s.Contains(body, `id="integration-action-items-`+storesuite.IntegrationID.String()+`" hx-swap-oob="innerHTML"`)
			s.Contains(body, `id="integration-oauth-content-`+storesuite.IntegrationID.String()+`" hx-swap-oob="innerHTML"`)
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

	s.Run("DetailSyncReloadIsOneShot", func() {
		rec := s.Request(
			http.MethodGet,
			"/tools/"+storesuite.IntegrationID.String(),
			nil,
		)
		s.Equal(http.StatusOK, rec.Code)
		s.Contains(
			rec.Body.String(),
			`hx-trigger="load, integration-updated from:body, integration-synced once from:body"`,
		)
	})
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
