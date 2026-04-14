package client_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/authcode"
	"go.rtnl.ai/endeavor/pkg/oauth/client/internal/httpx"
	"go.rtnl.ai/endeavor/pkg/oauth/client/wait"
)

//==================================================================================================
// NOTICE
//==================================================================================================
// Security boundary tests document threat-model assumptions for this client: OAuth state must bind
// redirect callbacks, metadata fetches stay on HTTP(S) URLs we allow, and the wait registry fails
// closed on mismatch. They complement pkg/mcp OAuth end-to-end tests, not replace them.
//==================================================================================================

// TestSecurity_ParseStateFromAuthorizeURL_missingState ensures we never register a callback wait
// without a bound OAuth state (CSRF token).
func TestSecurity_ParseStateFromAuthorizeURL_missingState(t *testing.T) {
	_, err := oauthclient.ParseStateFromAuthorizeURL("https://idp.example/oauth2/authorize?client_id=abc&response_type=code")
	require.ErrorIs(t, err, oauthclient.ErrOAuthAuthorizeURLMissingState)
}

// TestSecurity_AllowedMetadataURL_rejectsNonHTTPSSchemes blocks metadata fetches that would not be
// used for production AS/PRM discovery (SSRF hardening for file: and opaque schemes).
func TestSecurity_AllowedMetadataURL_rejectsNonHTTPSSchemes(t *testing.T) {
	require.False(t, httpx.AllowedMetadataURL("file:///etc/passwd"))
	require.False(t, httpx.AllowedMetadataURL("gopher://evil"))
	require.False(t, httpx.AllowedMetadataURL("/not-well-known/oauth-authorization-server"))
	require.True(t, httpx.AllowedMetadataURL("https://idp.example/.well-known/oauth-authorization-server"))
	require.True(t, httpx.AllowedMetadataURL("http://127.0.0.1:8080/.well-known/oauth-authorization-server"))
	require.True(t, httpx.AllowedMetadataURL("http://127.123.213.132:8080/.well-known/oauth-authorization-server"))
	require.True(t, httpx.AllowedMetadataURL("http://localhost:8080/.well-known/oauth-authorization-server"))
}

// TestSecurity_WaitRegistry_callbackStateMismatch fails closed: the blocked fetcher receives an
// error and Complete returns empty user data without surfacing a token path.
func TestSecurity_WaitRegistry_callbackStateMismatch(t *testing.T) {
	r := wait.NewRegistry[string](time.Minute)
	ch := r.Register("expected", "userdata")
	go func() {
		_, _, _ = r.Complete("expected", "code", "wrong-state", "")
	}()
	res := <-ch
	require.ErrorIs(t, res.Err, wait.ErrStateMismatch)
}

// TestSecurity_WaitRegistry_idpError_joinsTypedCause allows errors.As into wait.IdPQueryError for tracing.
func TestSecurity_WaitRegistry_idpError_joinsTypedCause(t *testing.T) {
	r := wait.NewRegistry[int](time.Minute)
	ch := r.Register("st", 42)
	go func() {
		_, _, _ = r.Complete("st", "", "", "access_denied")
	}()
	res := <-ch
	require.Error(t, res.Err)
	require.ErrorIs(t, res.Err, wait.ErrAuthorizationFromIdP)
	var idp *wait.IdPQueryError
	require.True(t, errors.As(res.Err, &idp))
	require.Equal(t, "access_denied", idp.QueryValue)
}

// TestSecurity_WaitRegistry_doubleCompleteAfterSuccess ensures a second callback for the same OAuth
// state cannot replay completion: the wait entry is consumed on first success (RFC 6749 state is one-time).
func TestSecurity_WaitRegistry_doubleCompleteAfterSuccess(t *testing.T) {
	r := wait.NewRegistry[int](time.Minute)
	ch := r.Register("state1", 42)
	done := make(chan struct{})
	go func() {
		defer close(done)
		res := <-ch
		require.NoError(t, res.Err)
		require.Equal(t, "c1", res.Code.Code)
	}()
	id, ok, err := r.Complete("state1", "c1", "state1", "")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 42, id)
	<-done

	_, ok2, err2 := r.Complete("state1", "c2", "state1", "")
	require.ErrorIs(t, err2, wait.ErrUnknownOrExpiredState)
	require.False(t, ok2)
}

// TestSecurity_PKCE_tokenEndpointRejectsVerifierMismatch documents that the token endpoint must reject
// exchanges when S256(code_verifier) does not match the authorization code’s code_challenge; our client
// should surface [oauthclient.ErrOAuthTokenExchange] rather than silently succeeding.
func TestSecurity_PKCE_tokenEndpointRejectsVerifierMismatch(t *testing.T) {
	const bogusChallenge = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" // never equals a real S256 output
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseForm(); err != nil {
			http.Error(w, "form", http.StatusBadRequest)
			return
		}
		ver := r.FormValue("code_verifier")
		sum := sha256.Sum256([]byte(ver))
		got := base64.RawURLEncoding.EncodeToString(sum[:])
		if got != bogusChallenge {
			http.Error(w, "pkce mismatch", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer"}`))
	}))
	t.Cleanup(srv.Close)

	base := strings.TrimSuffix(srv.URL, "/")
	asm := oauthclient.AuthServerMetadata{
		AuthorizationEndpoint: base + "/authorize",
		TokenEndpoint:         base + "/token",
	}

	_, err := authcode.Perform(authcode.PerformParams{
		Ctx:         context.Background(),
		HTTPClient:  srv.Client(),
		AuthServer:  asm,
		App:         oauthclient.RegisteredApp{ClientID: "test-client"},
		RedirectURL: base + "/cb",
		FetchCode: func(ctx context.Context, authURL string) (string, string, error) {
			u, perr := url.Parse(authURL)
			if perr != nil {
				return "", "", perr
			}
			return "authcode", u.Query().Get("state"), nil
		},
	})
	require.Error(t, err)
	require.ErrorIs(t, err, oauthclient.ErrOAuthTokenExchange)
}

// TestSecurity_Discovery_skipsPRMWhenResourceMismatch proves RFC 9728-style PRM whose "resource"
// does not match the discovery candidate is ignored so a mismatched document cannot steer issuer selection.
func TestSecurity_Discovery_skipsPRMWhenResourceMismatch(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/oauth-protected-resource/mcp", func(w http.ResponseWriter, r *http.Request) {
		prm := map[string]any{
			"resource":              "https://attacker.example/wrong-resource",
			"authorization_servers": []string{"https://attacker.example"},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(prm)
	})
	mux.HandleFunc("/.well-known/oauth-protected-resource", func(w http.ResponseWriter, r *http.Request) {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		rootResource := scheme + "://" + r.Host
		base := scheme + "://" + r.Host
		prm := map[string]any{
			"resource":              rootResource,
			"authorization_servers": []string{base},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(prm)
	})
	mux.HandleFunc("/.well-known/oauth-authorization-server", func(w http.ResponseWriter, r *http.Request) {
		scheme := "http"
		if r.TLS != nil {
			scheme = "https"
		}
		base := scheme + "://" + r.Host
		asm := map[string]any{
			"issuer":                 base,
			"authorization_endpoint": base + "/authorize",
			"token_endpoint":         base + "/token",
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(asm)
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	base := strings.TrimSuffix(srv.URL, "/")
	mcpURL := base + "/mcp"

	ctx := context.Background()
	octx, err := oauthclient.ResolveOAuthContext(ctx, mcpURL, srv.Client())
	require.NoError(t, err)
	require.Equal(t, base, octx.AuthServer.Issuer, "issuer must come from honest metadata, not attacker PRM at /mcp")
}
