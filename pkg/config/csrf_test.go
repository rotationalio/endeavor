package config_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
)

// Ensures configured trust origins cannot silently broaden beyond exact HTTP(S) browser origins.
func TestCSRFConfigValidate(t *testing.T) {
	require.NoError(t, (config.CSRFConfig{}).Validate())
	require.NoError(t, (config.CSRFConfig{
		ExpectedOrigins: []string{"https://app.example.com", "http://localhost:8000"},
		SafeHTTPMethods: []string{"GET", "HEAD", "OPTIONS"},
	}).Validate())

	for _, origin := range []string{
		"https://*.example.com",
		"https://app.example.com/path",
		"ftp://app.example.com",
		"https://user@app.example.com",
	} {
		require.Error(t, (config.CSRFConfig{ExpectedOrigins: []string{origin}}).Validate(), "origin %q must be rejected", origin)
	}
	require.Error(t, (config.CSRFConfig{SafeHTTPMethods: []string{"POST"}}).Validate())
}

// Confirms an empty configuration keeps Gimlet's safe-method and metadata policy defaults.
func TestCSRFConfigDefaultsUseGimletPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := csrfTestRouter(config.CSRFConfig{Namespace: "endeavor"})

	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(method, "/", nil))
		require.Equal(t, http.StatusNoContent, recorder.Code, method)
	}

	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "same-origin")
	request.Header.Set(csrf.HeaderSecFetchMode, "navigate")
	request.Header.Set(csrf.HeaderSecFetchDest, "document")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusNoContent, recorder.Code)

	request = httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "cross-site")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusForbidden, recorder.Code)
	require.Equal(t, csrf.ErrorRequestRejected, recorder.Header().Get("X-Endeavor-CSRF-Error"))
}

// Verifies all exposed policy options are mapped to Gimlet's middleware behavior.
func TestCSRFConfigOptionsApplyConfiguredPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	conf := config.CSRFConfig{
		Namespace:                "endeavor",
		SafeHTTPMethods:          []string{"GET"},
		ExpectedOrigins:          []string{"https://app.example.com"},
		AllowMissingMetadata:     true,
		AllowUnknownSite:         true,
		AllowSiteNone:            true,
		AllowedFetchModes:        []string{"cors"},
		AllowedFetchDestinations: []string{"empty"},
		RequireFetchMode:         true,
		RequireFetchDestination:  true,
	}
	router := csrfTestRouter(conf)

	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "same-site")
	request.Header.Set(csrf.HeaderOrigin, "https://app.example.com")
	request.Header.Set(csrf.HeaderSecFetchMode, "cors")
	request.Header.Set(csrf.HeaderSecFetchDest, "empty")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusNoContent, recorder.Code)

	request = httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "same-site")
	request.Header.Set(csrf.HeaderOrigin, "https://app.example.com")
	request.Header.Set(csrf.HeaderSecFetchMode, "navigate")
	request.Header.Set(csrf.HeaderSecFetchDest, "empty")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusForbidden, recorder.Code)

	request = httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "none")
	request.Header.Set(csrf.HeaderSecFetchMode, "cors")
	request.Header.Set(csrf.HeaderSecFetchDest, "empty")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusNoContent, recorder.Code)

	request = httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "future-site")
	request.Header.Set(csrf.HeaderSecFetchMode, "cors")
	request.Header.Set(csrf.HeaderSecFetchDest, "empty")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusNoContent, recorder.Code)

	request = httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "same-origin")
	request.Header.Set(csrf.HeaderSecFetchMode, "cors")
	recorder = httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusForbidden, recorder.Code)
}

// Confirms Disabled keeps the middleware installed while recording rejected requests and allowing them through.
func TestCSRFConfigDisabledUsesLogOnlyMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := csrfTestRouter(config.CSRFConfig{Disabled: true, Namespace: "endeavor"})
	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Header.Set(csrf.HeaderSecFetchSite, "cross-site")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusNoContent, recorder.Code)
	require.Empty(t, recorder.Header().Get("X-Endeavor-CSRF-Error"))
}

// Ensures the configured namespace consistently determines the CSRF rejection header.
func TestCSRFConfigErrorHeader(t *testing.T) {
	for namespace, expected := range map[string]string{
		"":                      "X-CSRF-Error",
		"endeavor":              "X-Endeavor-CSRF-Error",
		" Quarterdeck.Service ": "X-Quarterdeck_service-CSRF-Error",
	} {
		require.Equal(t, expected, (config.CSRFConfig{Namespace: namespace}).ErrorHeader())
	}
}

// Builds a minimal router so policy option tests exercise the same middleware configuration used by the server.
func csrfTestRouter(conf config.CSRFConfig) *gin.Engine {
	router := gin.New()
	router.Use(csrf.Middleware(conf.Options()...))
	router.Any("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	return router
}

// Ensures cross-origin browser clients can inspect the configured CSRF rejection header.
func TestCSRFCORSExposesConfiguredErrorHeader(t *testing.T) {
	conf := config.Config{CSRF: config.CSRFConfig{Namespace: "endeavor"}}
	corsConfig := conf.CORS()
	require.Contains(t, corsConfig.ExposeHeaders, "X-Endeavor-CSRF-Error")
}
