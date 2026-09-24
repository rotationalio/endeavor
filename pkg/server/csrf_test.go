package server_test

import (
	"net/http"
	"net/http/httptest"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/gimlet/auth"
)

// Verifies that the CSRF token endpoint uses host-only namespaced cookies.
func (s *ServerTestSuite) TestCSRFTokenEndpointUsesHostOnlyNamespacedCookies() {
	req := httptest.NewRequest(http.MethodGet, "/csrf", nil)
	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)

	require.Equal(s.T(), http.StatusNoContent, rec.Code)
	cookies := rec.Result().Cookies()
	require.Len(s.T(), cookies, 2)
	require.Equal(s.T(), "__Host-endeavor_csrf_token", cookies[0].Name)
	require.Equal(s.T(), "__Host-endeavor_csrf_reference_token", cookies[1].Name)
	require.True(s.T(), cookies[0].Secure)
	require.True(s.T(), cookies[1].Secure)
	require.Equal(s.T(), "/", cookies[0].Path)
	require.Equal(s.T(), "/", cookies[1].Path)
	require.False(s.T(), cookies[0].HttpOnly)
	require.True(s.T(), cookies[1].HttpOnly)
}

// Verifies that an existing browser token pair is preserved during bootstrap.
func (s *ServerTestSuite) TestCSRFTokenEndpointPreservesExistingCookies() {
	firstRequest := httptest.NewRequest(http.MethodGet, "/csrf", nil)
	firstResponse := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(firstResponse, firstRequest)

	require.Equal(s.T(), http.StatusNoContent, firstResponse.Code)
	cookies := firstResponse.Result().Cookies()
	require.Len(s.T(), cookies, 2)

	secondRequest := httptest.NewRequest(http.MethodGet, "/csrf", nil)
	for _, cookie := range cookies {
		secondRequest.AddCookie(cookie)
	}
	secondResponse := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(secondResponse, secondRequest)

	require.Equal(s.T(), http.StatusNoContent, secondResponse.Code)
	require.Empty(s.T(), secondResponse.Result().Cookies())
}

// Verifies that a missing browser token is marked for frontend recovery.
func (s *ServerTestSuite) TestCSRFProtectionMarksMissingToken() {
	req := httptest.NewRequest(http.MethodPost, "/v2/agents", nil)
	req.AddCookie(&http.Cookie{Name: auth.AccessTokenCookie, Value: s.Token})
	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)

	require.Equal(s.T(), http.StatusForbidden, rec.Code)
	require.Equal(s.T(), "csrf_token_invalid", rec.Header().Get("X-Endeavor-CSRF-Error"))
}

// Verifies that a request authenticated by a bearer token does not require CSRF.
func (s *ServerTestSuite) TestCSRFProtectionSkipsBearerAuthentication() {
	req := httptest.NewRequest(http.MethodPost, "/v2/agents", nil)
	req.Header.Set("Authorization", "Bearer "+s.Token)
	rec := httptest.NewRecorder()
	s.Srv.HTTPHandler().ServeHTTP(rec, req)

	require.NotEqual(s.T(), http.StatusForbidden, rec.Code)
}
