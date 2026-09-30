package server_test

// Cross-cutting APIv2 route tests (status, auth, pagination).

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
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

// TestV2Auth verifies registered APIv2 routes still require authentication.
// Routes are discovered from the Gin router so new authenticated routes are covered automatically.
func (s *ServerTestSuite) TestV2Auth() {
	// Gin does not expose route-group middleware through RouteInfo, so the
	// unauthenticated routes need to be excluded explicitly.
	public := map[string]bool{
		"/v2/status":            true,
		"/v2/docs":              true,
		"/v2/docs/openapi.:ext": true,

		"/v2/oauth/callback":         true,
		"/v2/media/secure":           true,
		"/v2/media/secure/:filename": true,
	}

	for _, route := range s.Srv.Routes() {
		if !strings.HasPrefix(route.Path, "/v2") {
			continue
		}

		if public[route.Path] {
			continue
		}

		s.Run(route.Method+" "+route.Path, func() {
			s.Run("Unauthenticated", func() {
				rec := s.RequestUnauth(route.Method, testRoutePath(route.Path), nil)
				s.Equal(http.StatusUnauthorized, rec.Code)
			})

			if route.Method == http.MethodGet ||
				route.Method == http.MethodHead ||
				route.Method == http.MethodOptions {
				return // don't check for CSRF on non-mutating requests
			}
		})
	}
}

// Checks every registered state-changing route, across public and authenticated groups, is protected before its handler runs.
func (s *ServerTestSuite) TestCSRFGlobalCoverage() {
	checked := 0
	for _, route := range s.Srv.Routes() {
		switch route.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			continue
		}

		path := testRoutePath(route.Path)
		req := httptest.NewRequest(route.Method, path, nil)
		rec := httptest.NewRecorder()
		s.Srv.HTTPHandler().ServeHTTP(rec, req)

		require.Equal(s.T(), http.StatusForbidden, rec.Code, route.Method+" "+route.Path)
		require.Equal(s.T(), "csrf_request_rejected", rec.Header().Get("X-Endeavor-CSRF-Error"), route.Method+" "+route.Path)
		checked++
	}
	require.NotZero(s.T(), checked)

	request := httptest.NewRequest(http.MethodPost, "/not-a-registered-route", nil)
	recorder := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(recorder, request)
	require.Equal(s.T(), http.StatusForbidden, recorder.Code)
	require.Equal(s.T(), "csrf_request_rejected", recorder.Header().Get("X-Endeavor-CSRF-Error"))
}

// Confirms same-site and metadata-free writes pass only when their Origin is explicitly trusted.
func (s *ServerTestSuite) TestCSRFTrustedOriginPolicy() {
	for _, requestHeaders := range []http.Header{
		{csrf.HeaderOrigin: []string{"https://app.example.com"}},
		{
			csrf.HeaderOrigin:       []string{"https://app.example.com"},
			csrf.HeaderSecFetchSite: []string{"same-site"},
		},
	} {
		req := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
		req.Header = requestHeaders
		rec := httptest.NewRecorder()
		s.Srv.HTTPHandler().ServeHTTP(rec, req)
		require.NotEqual(s.T(), http.StatusForbidden, rec.Code)
	}

	for _, site := range []string{"cross-site", "none"} {
		req := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
		req.Header.Set(csrf.HeaderOrigin, "https://app.example.com")
		req.Header.Set(csrf.HeaderSecFetchSite, site)
		rec := httptest.NewRecorder()
		s.Srv.HTTPHandler().ServeHTTP(rec, req)
		require.Equal(s.T(), http.StatusForbidden, rec.Code, site)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/login", nil)
	req.Header.Set(csrf.HeaderOrigin, "https://untrusted.example.com")
	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)
	require.Equal(s.T(), http.StatusForbidden, rec.Code)
}

// Confirms a same-origin request with an invalid bearer continues to normal route authentication after CSRF passes.
func (s *ServerTestSuite) TestCSRFDoesNotReplaceRouteAuthentication() {
	req := httptest.NewRequest(http.MethodPost, "/v2/agents", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	req.Header.Set(csrf.HeaderSecFetchSite, "same-origin")
	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)
	require.Equal(s.T(), http.StatusUnauthorized, rec.Code)
}

var routeParam = regexp.MustCompile(`:[^/]+|\*[^/]+`)

// testRoutePath substitutes path parameters and wildcards with concrete segments for HTTP route probes.
func testRoutePath(path string) string {
	return routeParam.ReplaceAllString(path, "this-is-a-test-value")
}
