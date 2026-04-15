package client_test

// Metadata discovery tests: RFC 9728-style PRM plus authorization-server metadata via httptest.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
)

// TestResolveOAuthContext_httptest exercises PRM + authorization-server discovery against a single test server.
func TestResolveOAuthContext_httptest(t *testing.T) {
	// Setup:
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := strings.TrimSuffix(srv.URL, "/")
		switch {
		case strings.HasPrefix(r.URL.Path, "/.well-known/oauth-protected-resource"):
			appResource := base + "/mcp"
			prm := oauthclient.ProtectedResourceMetadata{
				Resource:             appResource,
				AuthorizationServers: []string{base},
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(prm)
		case strings.HasPrefix(r.URL.Path, "/.well-known/oauth-authorization-server"):
			asMeta := oauthclient.AuthServerMetadata{
				Issuer:                base,
				AuthorizationEndpoint: base + "/authorize",
				TokenEndpoint:         base + "/token",
				RegistrationEndpoint:  base + "/register",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(asMeta)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	base := strings.TrimSuffix(srv.URL, "/")
	appURL := base + "/mcp"

	ctx := context.Background()

	// Exercise:
	octx, err := oauthclient.ResolveOAuthContext(ctx, appURL, srv.Client())
	require.NoError(t, err)

	// Assert:
	require.Equal(t, base, octx.ServiceKey.IssuerURL)
	require.Equal(t, base+"/mcp", octx.ServiceKey.AppURL)
	require.Equal(t, base+"/register", octx.AuthServer.RegistrationEndpoint)
}

// TestResolveOAuthContext_prmResourceMismatch_skipsBadDocument verifies RFC 9728-style binding: a PRM
// whose resource field does not match the candidate URL is ignored; discovery succeeds on the next candidate.
func TestResolveOAuthContext_prmResourceMismatch_skipsBadDocument(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := strings.TrimSuffix(srv.URL, "/")
		switch {
		case r.URL.Path == "/.well-known/oauth-protected-resource/mcp":
			// Lying document: wrong resource should not be trusted.
			prm := oauthclient.ProtectedResourceMetadata{
				Resource:             "https://attacker.example/wrong",
				AuthorizationServers: []string{base},
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(prm)
		case r.URL.Path == "/.well-known/oauth-protected-resource":
			prm := oauthclient.ProtectedResourceMetadata{
				Resource:             base,
				AuthorizationServers: []string{base},
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(prm)
		case strings.HasPrefix(r.URL.Path, "/.well-known/oauth-authorization-server"):
			asMeta := oauthclient.AuthServerMetadata{
				Issuer:                base,
				AuthorizationEndpoint: base + "/authorize",
				TokenEndpoint:         base + "/token",
				RegistrationEndpoint:  base + "/register",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(asMeta)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	base := strings.TrimSuffix(srv.URL, "/")
	appURL := base + "/mcp"
	octx, err := oauthclient.ResolveOAuthContext(context.Background(), appURL, srv.Client())
	require.NoError(t, err)
	require.Equal(t, base, octx.ServiceKey.IssuerURL)
	require.Equal(t, base+"/mcp", octx.ServiceKey.AppURL)
}

// TestResolveOAuthContext_noWellKnownFails verifies strict RFC discovery errors when no metadata is published.
func TestResolveOAuthContext_noWellKnownFails(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)

	appURL := strings.TrimSuffix(srv.URL, "/") + "/mcp"
	_, err := oauthclient.ResolveOAuthContext(context.Background(), appURL, srv.Client())
	require.Error(t, err)
	require.ErrorIs(t, err, oauthclient.ErrProtectedResourceMetadataUnavailable)
}
