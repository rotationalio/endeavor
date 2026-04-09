package authcode_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/authcode"
)

// Tests for [authcode.Perform] validation and state checks without standing up a token endpoint.

// TestPerform_nilFetchCode returns [client.ErrOAuthInteractiveRequired].
func TestPerform_nilFetchCode(t *testing.T) {
	_, err := authcode.Perform(authcode.PerformParams{
		Ctx:        context.Background(),
		HTTPClient: nil,
		AuthServer: client.AuthServerMetadata{
			AuthorizationEndpoint: "https://as/authorize",
			TokenEndpoint:         "https://as/token",
		},
		App:         client.RegisteredApp{ClientID: "c"},
		RedirectURL: "http://localhost/cb",
		FetchCode:   nil,
	})
	require.ErrorIs(t, err, client.ErrOAuthInteractiveRequired)
}

// TestPerform_emptyRedirectURL returns [client.ErrMissingRedirectURI].
func TestPerform_emptyRedirectURL(t *testing.T) {
	_, err := authcode.Perform(authcode.PerformParams{
		Ctx: context.Background(),
		AuthServer: client.AuthServerMetadata{
			AuthorizationEndpoint: "https://as/authorize",
			TokenEndpoint:         "https://as/token",
		},
		App:         client.RegisteredApp{ClientID: "c"},
		RedirectURL: "",
		FetchCode: func(ctx context.Context, authorizeURL string) (string, string, error) {
			return "x", "y", nil
		},
	})
	require.ErrorIs(t, err, client.ErrMissingRedirectURI)
}

// TestPerform_missingAuthEndpoints returns [client.ErrOAuthMissingAuthEndpoints].
func TestPerform_missingAuthEndpoints(t *testing.T) {
	_, err := authcode.Perform(authcode.PerformParams{
		Ctx:         context.Background(),
		AuthServer:  client.AuthServerMetadata{},
		App:         client.RegisteredApp{ClientID: "c"},
		RedirectURL: "http://localhost/cb",
		FetchCode: func(ctx context.Context, authorizeURL string) (string, string, error) {
			return "code", "state", nil
		},
	})
	require.ErrorIs(t, err, client.ErrOAuthMissingAuthEndpoints)
}

// TestPerform_fetchReturnsWrongState returns [client.ErrOAuthStateMismatch].
func TestPerform_fetchReturnsWrongState(t *testing.T) {
	_, err := authcode.Perform(authcode.PerformParams{
		Ctx: context.Background(),
		AuthServer: client.AuthServerMetadata{
			AuthorizationEndpoint: "https://as/authorize",
			TokenEndpoint:         "https://as/token",
		},
		App:         client.RegisteredApp{ClientID: "c"},
		RedirectURL: "http://localhost/cb",
		FetchCode: func(ctx context.Context, authorizeURL string) (string, string, error) {
			return "code", "not-the-generated-state", nil
		},
	})
	require.ErrorIs(t, err, client.ErrOAuthStateMismatch)
}

// TestPerform_success_tokenExchange runs PKCE + token POST against a minimal fake AS (no browser).
func TestPerform_success_tokenExchange(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			http.NotFound(w, r)
			return
		}
		require.Equal(t, http.MethodPost, r.Method)
		require.NoError(t, r.ParseForm())
		require.NotEmpty(t, r.Form.Get("code_verifier"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"access_token": "fake-access",
			"token_type":   "Bearer",
			"expires_in":   3600,
		}))
	}))
	t.Cleanup(srv.Close)
	base := strings.TrimSuffix(srv.URL, "/")

	res, err := authcode.Perform(authcode.PerformParams{
		Ctx:        context.Background(),
		HTTPClient: srv.Client(),
		AuthServer: client.AuthServerMetadata{
			AuthorizationEndpoint: base + "/authorize",
			TokenEndpoint:         base + "/token",
		},
		App:         client.RegisteredApp{ClientID: "test-client"},
		RedirectURL: "http://127.0.0.1/cb",
		ResourceURL: "https://resource.example/r",
		FetchCode: func(ctx context.Context, authorizeURL string) (string, string, error) {
			u, perr := url.Parse(authorizeURL)
			if perr != nil {
				return "", "", perr
			}
			st := u.Query().Get("state")
			require.NotEmpty(t, st)
			require.NotEmpty(t, u.Query().Get("code_challenge"))
			return "fake-auth-code", st, nil
		},
	})
	require.NoError(t, err)
	require.NotNil(t, res.Token)
	require.Equal(t, "fake-access", res.Token.AccessToken)
	require.NotNil(t, res.Config)
	require.Equal(t, base+"/token", res.Config.Endpoint.TokenURL)
}
