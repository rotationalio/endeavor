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
