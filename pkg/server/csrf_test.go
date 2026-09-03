package server_test

import (
	"net/http"
	"net/http/httptest"

	"github.com/stretchr/testify/require"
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
