package scene

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Exposes the configured origin and namespaced CSRF request metadata.
func TestWithQuarterdeckCSRFAuthenticationNames(t *testing.T) {
	scene := Scene{}
	scene.WithQuarterdeck("https://auth.example.com", "quarterdeck")

	require.Equal(t, "https://auth.example.com", scene[QuarterdeckURL])
	require.Equal(t, "quarterdeck_csrf_token", scene[QuarterdeckCSRFCookie])
	require.Equal(t, "X-Quarterdeck-CSRF-Token", scene[QuarterdeckCSRFHeader])
}

// Normalizes unsafe namespace characters before deriving browser-facing names.
func TestWithQuarterdeckNormalizesNamespace(t *testing.T) {
	scene := Scene{}
	scene.WithQuarterdeck("https://auth.example.com", " Quarterdeck.Service ")

	require.Equal(t, "quarterdeck_service_csrf_token", scene[QuarterdeckCSRFCookie])
	require.Equal(t, "X-Quarterdeck_service-CSRF-Token", scene[QuarterdeckCSRFHeader])
}

// Preserves Gimlet's legacy names when no namespace is configured.
func TestWithQuarterdeckNoNamespace(t *testing.T) {
	scene := Scene{}
	scene.WithQuarterdeck("https://auth.example.com", "")

	require.Equal(t, "csrf_token", scene[QuarterdeckCSRFCookie])
	require.Equal(t, "X-CSRF-Token", scene[QuarterdeckCSRFHeader])
}

// Uses non-host-only cookies for local HTTP development, while HTTPS and
// non-local HTTP origins use the secure host-only cookie prefix.
func TestSecureCSRFCookies(t *testing.T) {
	require.False(t, secureCSRFCookies("http://localhost:8000"))
	require.True(t, secureCSRFCookies("http://127.0.0.1:8000"))
	require.True(t, secureCSRFCookies("https://localhost:8000"))
	require.True(t, secureCSRFCookies("https://endeavor.example.com"))
}

// Prefixes the browser-readable CSRF cookie with __Host- when the server uses
// host-only cookies, while leaving the header name unchanged.
func TestCSRFNamesHostOnly(t *testing.T) {
	cookie, header := csrfNames("endeavor", true)
	require.Equal(t, "__Host-endeavor_csrf_token", cookie)
	require.Equal(t, "X-Endeavor-CSRF-Token", header)
}
