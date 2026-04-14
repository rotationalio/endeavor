package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
)

// TestServiceKey_Normalize_stableTrailingSlash ensures trailing slash differences normalize to the same key.
func TestServiceKey_Normalize_stableTrailingSlash(t *testing.T) {
	k := oauthclient.ServiceKey{
		IssuerURL: "https://issuer.example/",
		AppURL:    "https://app.example/mcp/",
	}

	n, err := k.Normalize()
	require.NoError(t, err)
	k2 := oauthclient.ServiceKey{
		IssuerURL: "https://issuer.example",
		AppURL:    "https://app.example/mcp",
	}

	n2, err := k2.Normalize()
	require.NoError(t, err)
	require.Equal(t, n, n2)
}

// TestServiceKey_MapLookup ensures map keys match after [ServiceKey.Normalize] (stable IssuerURL/AppURL identity).
func TestServiceKey_MapLookup(t *testing.T) {
	m := make(map[oauthclient.ServiceKey]string)
	k1, _ := oauthclient.ServiceKey{
		IssuerURL: "https://as.test",
		AppURL:    "https://rs.test/mcp",
	}.Normalize()

	m[k1] = "ok"
	k2, _ := oauthclient.ServiceKey{
		IssuerURL: "https://as.test/",
		AppURL:    "https://rs.test/mcp/",
	}.Normalize()

	require.Equal(t, "ok", m[k2])
}
