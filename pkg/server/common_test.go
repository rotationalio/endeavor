package server_test

// Cross-cutting APIv2 route tests (status, auth, pagination).

import (
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2"
)

//=============================================================================
// Status
//=============================================================================

// TestV2Status verifies the public /v2/status endpoint is reachable without authentication.
func (s *ServerTestSuite) TestV2Status() {
	s.Run("Unauthenticated", func() {
		rec := s.RequestUnauth(http.MethodGet, "/v2/status", nil)
		s.Equal(http.StatusOK, rec.Code)

		var out api.StatusReply
		s.DecodeJSON(rec, &out)
		s.NotEmpty(out.Status)
		s.NotEmpty(out.Version)
		s.NotEmpty(out.Uptime)
	})

	s.Run("Authenticated", func() {
		rec := s.Request(http.MethodGet, "/v2/status", nil)
		s.Equal(http.StatusOK, rec.Code)

		var out api.StatusReply
		s.DecodeJSON(rec, &out)
		s.NotEmpty(out.Status)
		s.NotEmpty(out.Version)
		s.NotEmpty(out.Uptime)
	})

	s.Run("Unhealthy", func() {
		s.Srv.Unhealthy()
		s.T().Cleanup(func() { s.Srv.Healthy() })

		rec := s.RequestUnauth(http.MethodGet, "/v2/status", nil)
		s.Equal(http.StatusOK, rec.Code)

		var out api.StatusReply
		s.DecodeJSON(rec, &out)
		s.Equal("unhealthy", out.Status)
		s.NotEmpty(out.Version)
		s.NotEmpty(out.Uptime)
	})
}

//=============================================================================
// Auth
//=============================================================================

// TestV2Auth verifies first-group list and create routes reject unauthenticated requests.
func (s *ServerTestSuite) TestV2Auth() {
	routes := []struct {
		name   string
		method string
		path   string
	}{
		// TODO: figure out how to test all authenticated routes here without having to hardcode them
		{"ProvidersList", http.MethodGet, "/v2/providers"},
		{"ProviderTypesList", http.MethodGet, "/v2/providers/types"},
		{"ProvidersCreate", http.MethodPost, "/v2/providers"},
		{"ModelsList", http.MethodGet, "/v2/models"},
		{"LicensesList", http.MethodGet, "/v2/licenses"},
		{"AgentsList", http.MethodGet, "/v2/agents"},
		{"AgentsCreate", http.MethodPost, "/v2/agents"},
	}

	for _, tc := range routes {
		s.Run(tc.name, func() {
			rec := s.RequestUnauth(tc.method, tc.path, map[string]any{})
			s.Equal(http.StatusUnauthorized, rec.Code)
		})
	}
}
