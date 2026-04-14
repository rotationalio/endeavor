// Package authcode runs the OAuth 2.0 authorization code grant with PKCE (RFC 7636) and the
// optional "resource" parameter used by MCP authorization (RFC 8707-style resource indicators).
//
// The caller supplies [PerformParams.FetchCode], which typically opens a browser and blocks until
// the user’s redirect is delivered to an HTTP callback that completes a [go.rtnl.ai/endeavor/pkg/oauth/client/wait.Registry].
package authcode

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"

	"golang.org/x/oauth2"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/oauth/client/authcode")

// PerformParams configures a single authorization-code exchange (no refresh yet — token is fresh).
type PerformParams struct {
	// Ctx is the request context; if nil, [Perform] uses [context.Background].
	Ctx context.Context
	// HTTPClient is used for the token endpoint POST; if nil, [http.DefaultClient] is used.
	// The authorize step uses whatever client [FetchCode] uses (often a browser), not this field.
	HTTPClient *http.Client
	// AuthServer must include non-empty AuthorizationEndpoint and TokenEndpoint (from RFC 8414 metadata or equivalent).
	AuthServer oauthclient.AuthServerMetadata
	// App supplies client_id and optional client_secret for the token request and for [ClientOAuth2Config].
	App oauthclient.RegisteredApp
	// RedirectURL is the registered redirect_uri; must match what the IdP will send users back to.
	RedirectURL string
	// ResourceURL, if non-empty, is sent as the RFC 8707 "resource" parameter on both authorize and token requests
	// (used by MCP and other resource-indicator profiles).
	ResourceURL string
	// FetchCode opens the authorization URL (e.g. browser), blocks until the user completes login/consent,
	// then returns the authorization code and the "state" value from the redirect. The returned state must
	// equal the value [Perform] embedded in the authorize URL or [oauthclient.ErrOAuthStateMismatch] is returned.
	FetchCode func(ctx context.Context, authorizeURL string) (code, state string, err error)
}

// Result holds the access token and the [oauth2.Config] used for exchange so callers can build
// an [oauth2.Transport] / [oauth2.Config.Client] for refresh.
type Result struct {
	Token  *oauth2.Token
	Config *oauth2.Config
}

// ClientOAuth2Config builds an [oauth2.Config] for token refresh using the same rules as
// [Perform] (token endpoint auth method selection, client credentials). Callers reuse this
// with [oauth2.ReuseTokenSource] when reconnecting a transport without repeating the auth code flow.
func ClientOAuth2Config(authServer oauthclient.AuthServerMetadata, app oauthclient.RegisteredApp, redirectURL string) *oauth2.Config {
	authStyle := selectTokenAuthMethod(authServer.TokenEndpointAuthMethodsSupported)
	return &oauth2.Config{
		ClientID:     app.ClientID,
		ClientSecret: app.ClientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:   authServer.AuthorizationEndpoint,
			TokenURL:  authServer.TokenEndpoint,
			AuthStyle: authStyle,
		},
		RedirectURL: redirectURL,
	}
}

// Perform runs PKCE + authorization code + token endpoint exchange.
//
// Steps: validate inputs; build [oauth2.Config] (see [ClientOAuth2Config]); generate PKCE verifier and
// cryptographically random state; build the authorize URL (S256 challenge, optional resource); call
// [PerformParams.FetchCode]; verify state; exchange the code at the token endpoint with the verifier
// (and optional resource again). On success, returns a fresh token and the config for later refresh.
func Perform(p PerformParams) (*Result, error) {
	ctx := p.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "oauth.client.authcode.perform")
	var err error
	defer func() { spanEnd("oauth authcode perform finished", err) }()

	// --- Validate required inputs (interactive hook, HTTP client default, endpoints, redirect). ---
	if p.FetchCode == nil {
		err = oauthclient.ErrOAuthInteractiveRequired
		teltrace.AddSpanEvent(ctx, "oauth.authcode.missing_fetch_code")
		return nil, err
	}
	if p.HTTPClient == nil {
		p.HTTPClient = http.DefaultClient
	}
	if p.RedirectURL == "" {
		err = oauthclient.ErrMissingRedirectURI
		teltrace.AddSpanEvent(ctx, "oauth.authcode.empty_redirect")
		return nil, err
	}
	if p.AuthServer.AuthorizationEndpoint == "" || p.AuthServer.TokenEndpoint == "" {
		err = oauthclient.ErrOAuthMissingAuthEndpoints
		teltrace.AddSpanEvent(ctx, "oauth.authcode.missing_endpoints")
		return nil, err
	}

	cfg := ClientOAuth2Config(p.AuthServer, p.App, p.RedirectURL)

	// --- PKCE: verifier for S256; state binds this request to the eventual redirect. ---
	verifier := oauth2.GenerateVerifier()
	state, genErr := randomState()
	if genErr != nil {
		err = errors.Join(oauthclient.ErrOAuthStateMismatch, genErr)
		teltrace.AddSpanEvent(ctx, "oauth.authcode.state_random_failed")
		return nil, err
	}

	// --- Authorize URL: code_challenge (S256), optional resource indicator (RFC 8707). ---
	authOpts := []oauth2.AuthCodeOption{
		oauth2.S256ChallengeOption(verifier),
	}
	if p.ResourceURL != "" {
		authOpts = append(authOpts, oauth2.SetAuthURLParam("resource", p.ResourceURL))
	}
	authURL := cfg.AuthCodeURL(state, authOpts...)

	// Span Event:
	// oauth.authcode.authorize_url_built — only when [oauthclient.InteractiveAllowed] (browser / workspace
	// connect path). Records safe shape of the IdP authorize request: our public redirect_uri, authorize
	// endpoint host and path, sorted query parameter names only (no values), lengths for state and
	// code_challenge, and whether redirect_uri in the query matches our configured URL. Omits the full
	// authorize URL and any secret material.
	if oauthclient.InteractiveAllowed(ctx) {
		ev := []attribute.KeyValue{
			teltrace.EndeavorString("oauth.callback.redirect_uri", p.RedirectURL),
			teltrace.EndeavorInt("oauth.state.len", len(state)),
		}
		if u, uerr := url.Parse(authURL); uerr == nil {
			ev = append(ev,
				teltrace.EndeavorString("oauth.authorize.endpoint.host", u.Host),
				teltrace.EndeavorString("oauth.authorize.endpoint.path", u.Path),
			)
			q := u.Query()
			names := make([]string, 0, len(q))
			for k := range q {
				names = append(names, k)
			}
			slices.Sort(names)
			ev = append(ev, teltrace.EndeavorString("oauth.authorize.query_param_names", strings.Join(names, ",")))
			ruQ := q.Get("redirect_uri")
			decRU, _ := url.QueryUnescape(ruQ)
			matches := p.RedirectURL == decRU || p.RedirectURL == ruQ
			ev = append(ev, attribute.Bool("redirect_uri.matches_config", matches))
			ev = append(ev, teltrace.EndeavorInt("oauth.code_challenge.len", len(q.Get("code_challenge"))))
		}
		teltrace.AddSpanEvent(ctx, "oauth.authcode.authorize_url_built", ev...)
	}

	// --- User/agent step: obtain ?code=… and state from redirect (caller-defined). ---
	// NOTE: will usually block in FetchCode for user interaction
	code, returnedState, ferr := p.FetchCode(ctx, authURL)
	if ferr != nil {
		err = ferr
		if errors.Is(ferr, oauthclient.ErrOAuthInteractiveRequired) {
			// Expected when callers forbid browser OAuth (e.g. background refresh); not an operational failure.
			rlog.DebugAttrs(ctx, "oauth authcode: fetch code skipped (interactive required)",
				slog.Any("error", err))
			teltrace.AddSpanEvent(ctx, "oauth.authcode.interactive_required")
		} else {
			rlog.ErrorAttrs(ctx, "oauth fetch code failed", slog.Any("error", err))
			teltrace.AddSpanEvent(ctx, "oauth.authcode.fetch_code_failed")
		}
		return nil, err
	}
	if returnedState != state {
		err = oauthclient.ErrOAuthStateMismatch
		teltrace.AddSpanEvent(ctx, "oauth.authcode.state_mismatch")
		return nil, err
	}

	// --- Token endpoint: code_verifier proves possession of the original verifier; resource repeated if used at authorize. ---
	exOpts := []oauth2.AuthCodeOption{oauth2.VerifierOption(verifier)}
	if p.ResourceURL != "" {
		exOpts = append(exOpts, oauth2.SetAuthURLParam("resource", p.ResourceURL))
	}

	// Span Event:
	// oauth.authcode.token_request — only when [oauthclient.InteractiveAllowed]. Emitted immediately before
	// the token endpoint POST: public client_id, whether a client_secret exists (not its value), and how
	// golang.org/x/oauth2 will send the secret (header vs body vs auto-detect) when present.
	if oauthclient.InteractiveAllowed(ctx) {
		sec := p.App.ClientSecret != ""
		ev := []attribute.KeyValue{
			teltrace.EndeavorString("oauth.client_id", p.App.ClientID),
			attribute.Bool("oauth.client_secret_present", sec),
		}
		if sec {
			switch cfg.Endpoint.AuthStyle {
			case oauth2.AuthStyleInHeader:
				ev = append(ev,
					attribute.Bool("oauth.token.client_secret_in_header", true),
					attribute.Bool("oauth.token.client_secret_in_body", false),
				)
			case oauth2.AuthStyleInParams:
				ev = append(ev,
					attribute.Bool("oauth.token.client_secret_in_header", false),
					attribute.Bool("oauth.token.client_secret_in_body", true),
				)
			default:
				ev = append(ev,
					attribute.Bool("oauth.token.client_secret_in_header", false),
					attribute.Bool("oauth.token.client_secret_in_body", false),
					teltrace.EndeavorString("oauth.token.client_secret_auth_style", "auto_detect"),
				)
			}
		}
		teltrace.AddSpanEvent(ctx, "oauth.authcode.token_request", ev...)
	}

	var tok *oauth2.Token
	clientCtx := context.WithValue(ctx, oauth2.HTTPClient, p.HTTPClient)
	tok, err = cfg.Exchange(clientCtx, code, exOpts...)
	if err != nil {
		rlog.ErrorAttrs(ctx, "oauth token exchange failed", slog.Any("error", err))
		teltrace.AddSpanEvent(ctx, "oauth.authcode.exchange_failed")
		return nil, errors.Join(oauthclient.ErrOAuthTokenExchange, err)
	}
	span.SetAttributes(teltrace.EndeavorString("oauth.token_type", tok.TokenType))
	return &Result{Token: tok, Config: cfg}, nil
}

// randomState returns a cryptographically random 32-character hex string (16 bytes,
// 128 bits) suitable for OAuth "state" parameter.
func randomState() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// selectTokenAuthMethod picks how the token endpoint receives client credentials, using the AS-advertised
// token_endpoint_auth_methods_supported when present. Preference: client_secret_post, then client_secret_basic;
// otherwise [oauth2.AuthStyleAutoDetect] lets golang.org/x/oauth2 negotiate.
func selectTokenAuthMethod(supported []string) oauth2.AuthStyle {
	prefOrder := []string{
		"client_secret_post",
		"client_secret_basic",
	}
	for _, method := range prefOrder {
		if slices.Contains(supported, method) {
			return authMethodToStyle(method)
		}
	}
	return oauth2.AuthStyleAutoDetect
}

// authMethodToStyle maps RFC 8414 method names to x/oauth2 transport behavior.
// "none" (public clients) uses in-params style so no Basic secret header is sent.
func authMethodToStyle(method string) oauth2.AuthStyle {
	switch method {
	case "client_secret_post":
		return oauth2.AuthStyleInParams
	case "client_secret_basic":
		return oauth2.AuthStyleInHeader
	case "none":
		return oauth2.AuthStyleInParams
	default:
		return oauth2.AuthStyleInHeader
	}
}
