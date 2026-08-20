package server_test

// Cross-cutting APIv2 route tests (status, auth, pagination).

import (
	"net/http"
	"regexp"
	"strings"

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

// TestV2Auth verifies all registered authenticated APIv2 routes reject
// unauthenticated requests. Routes are discovered from the Gin router so new
// authenticated routes are covered automatically.
func (s *ServerTestSuite) TestV2Auth() {
	// Gin does not expose route-group middleware through RouteInfo, so the
	// unauthenticated routes need to be excluded explicitly.
	public := map[string]bool{
		"/v2/status":                 true,
		"/v2/docs":                   true,
		"/v2/docs/openapi.:ext":      true,
		"/v2/authenticate":           true,
		"/v2/reauthenticate":         true,
		"/v2/forgot-password":        true,
		"/v2/reset-password":         true,
		"/v2/oauth/callback":         true,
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
			rec := s.RequestUnauth(route.Method, testRoutePath(route.Path), nil)
			s.Equal(http.StatusUnauthorized, rec.Code)
		})
	}
}

var routeParam = regexp.MustCompile(`:[^/]+`)

func testRoutePath(path string) string {
	// Since the routes are supposed to return 'Unauthorized', replace route params with any test value.
	return routeParam.ReplaceAllString(path, "this-is-a-test-value")
}
