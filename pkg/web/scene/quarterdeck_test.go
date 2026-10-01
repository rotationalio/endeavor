package scene

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
)

// Ensures shared template data uses the configured Quarterdeck URL and service-specific CSRF error headers.
func TestTemplateDataUsesConfiguredQuarterdeckURLAndCSRFHeaders(t *testing.T) {
	Configure(config.Config{
		CSRF: config.CSRFConfig{Namespace: "endeavor"},
		Auth: config.AuthConfig{
			QuarterdeckURL:           "https://auth.example.com",
			QuarterdeckCSRFNamespace: "Auth.Guard",
		},
	})

	page := New(nil)
	require.Equal(t, "https://auth.example.com", page[QuarterdeckURL])
	require.Equal(t, "X-Endeavor-CSRF-Error", page[CSRFErrorHeader])
	require.Equal(t, "X-Auth_guard-CSRF-Error", page[QuarterdeckCSRFErrorHeader])
}
