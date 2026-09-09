package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/stretchr/testify/require"
)

// A Bearer challenge resolves to validated protected-resource metadata without
// changing the anonymous request.
func TestProtectedResourceProbeFindsBearerChallenge(t *testing.T) {
	var (
		server              *httptest.Server
		authorizationHeader string
	)
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/oauth-protected-resource":
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(oauthex.ProtectedResourceMetadata{
				Resource:             server.URL + "/mcp",
				AuthorizationServers: []string{"https://issuer.example.com"},
			}))
		default:
			authorizationHeader = r.Header.Get("Authorization")
			w.Header().Set("WWW-Authenticate", fmt.Sprintf(
				`Bearer resource_metadata=%q, scope="tools.read prompts.read"`,
				server.URL+"/.well-known/oauth-protected-resource",
			))
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	t.Cleanup(server.Close)

	probe := NewProtectedResourceProbe(server.Client())
	response, err := probe.Client().Get(server.URL + "/mcp")
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	protected, found, err := probe.Challenge(context.Background())

	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "https://issuer.example.com", protected.Issuer)
	require.Equal(t, server.URL+"/mcp", protected.Resource)
	require.Equal(t, []string{"prompts.read", "tools.read"}, protected.Scopes)
	require.Empty(t, authorizationHeader)
}

// Protected-resource discovery handles explicit metadata, RFC 9728 fallback,
// and non-Bearer challenges distinctly.
func TestProtectedResourceProbeChallengeCases(t *testing.T) {
	tests := []struct {
		name       string
		challenge  string
		wantFound  bool
		wantIssuer string
		wantScopes []string
	}{
		{
			name:       "bearer with metadata URL",
			challenge:  `Bearer resource_metadata="/metadata", scope="read"`,
			wantFound:  true,
			wantIssuer: "https://issuer.example.com",
			wantScopes: []string{"read"},
		},
		{
			name:       "bearer without metadata URL",
			challenge:  `Bearer scope="write"`,
			wantFound:  true,
			wantIssuer: "https://issuer.example.com",
			wantScopes: []string{"write"},
		},
		{
			name:      "no bearer challenge",
			challenge: `Basic realm="protected"`,
			wantFound: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var server *httptest.Server
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/metadata":
					writeProtectedResourceMetadata(t, w, server.URL+"/mcp")
				case "/.well-known/oauth-protected-resource/mcp":
					http.NotFound(w, r)
				case "/.well-known/oauth-protected-resource":
					writeProtectedResourceMetadata(t, w, server.URL+"/mcp")
				default:
					challenge := strings.ReplaceAll(test.challenge, "/metadata", server.URL+"/metadata")
					w.Header().Set("WWW-Authenticate", challenge)
					w.WriteHeader(http.StatusUnauthorized)
				}
			}))
			t.Cleanup(server.Close)

			probe := NewProtectedResourceProbe(server.Client())
			response, err := probe.Client().Get(server.URL + "/mcp")
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())
			protected, found, err := probe.Challenge(context.Background())

			require.NoError(t, err)
			require.Equal(t, test.wantFound, found)
			if !test.wantFound {
				require.Nil(t, protected)
				return
			}
			require.Equal(t, test.wantIssuer, protected.Issuer)
			require.Equal(t, server.URL+"/mcp", protected.Resource)
			require.Equal(t, test.wantScopes, protected.Scopes)
		})
	}
}

func writeProtectedResourceMetadata(t *testing.T, w http.ResponseWriter, resource string) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	require.NoError(t, json.NewEncoder(w).Encode(oauthex.ProtectedResourceMetadata{
		Resource:             resource,
		AuthorizationServers: []string{"https://issuer.example.com"},
	}))
}

// A non-Bearer response remains unrelated to OAuth protected-resource
// discovery.
func TestProtectedResourceProbeIgnoresBasicChallenge(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="protected"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(server.Close)

	probe := NewProtectedResourceProbe(server.Client())
	response, err := probe.Client().Get(server.URL)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	protected, found, err := probe.Challenge(context.Background())

	require.NoError(t, err)
	require.False(t, found)
	require.Nil(t, protected)
}
