package scene

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
)

// Ensures templates expose independent CSRF error headers for Endeavor and Quarterdeck responses.
func TestCSRFErrorHeadersUseConfiguredServices(t *testing.T) {
	Configure(config.Config{
		CSRF: config.CSRFConfig{Namespace: "endeavor"},
		Auth: config.AuthConfig{QuarterdeckCSRFNamespace: "Auth.Guard"},
	})

	page := New(nil)
	require.Equal(t, "X-Endeavor-CSRF-Error", page[CSRFErrorHeader])
	require.Equal(t, "X-Auth_guard-CSRF-Error", page[QuarterdeckCSRFErrorHeader])
}
