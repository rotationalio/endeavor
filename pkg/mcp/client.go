package mcp

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/enum"
	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp/session"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/authcode"
	oauthmcpextra "go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"

	"log/slog"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"go.rtnl.ai/x/rlog"
)

// -----------------------------------------------------------------------------
// Constants (gateway branding and SDK tuning)
// -----------------------------------------------------------------------------

const (
	GatewayClientName  = "endeavor_mcp_gateway"
	GatewayClientTitle = "Rotational Endeavor MCP Gateway (https://rotational.ai)"

	// gatewayMCPKeepAlive is the MCP SDK gateway client keepalive interval for streamable sessions.
	gatewayMCPKeepAlive = 5 * time.Minute
)

// -----------------------------------------------------------------------------
// Public: Client type and construction
// -----------------------------------------------------------------------------

// Client is the cached MCP gateway client for one [models.Integration]: store
// metadata on the struct, streamable SDK connection state in session, OAuth access
// token in oauthToken (guarded by oauthMu).
//
// The session field is a [session.Session]: it stores the [*mcpsdk.ClientSession]
// pointer and its own mutex. Use [session.RunWithSessionRLock],
// [session.RunWithSessionSnapshot], or [session.RunWithSessionExclusive] with
// &c.session from package mcp. Read helpers report a missing live session with
// [session.ErrNoLiveSession]; map as needed (see [errNoClientSessionIfNoLive]).
//
// [Client.repairSession] takes session’s exclusive lock; do not call it from code
// that already holds that lock (for example from inside the callback passed to
// [session.RunWithSessionExclusive]). [Client.EnsureSessionHealthy] runs Ping
// under session’s read lock, releases it, then may call repairSession.
//
// oauthMu protects only oauthToken. Close locks oauthMu, clears oauthToken,
// unlocks, then closes the SDK session inside [session.RunWithSessionExclusive]
// (those two locks are never held together). Reconnect and repair run entirely
// under session’s exclusive lock; they take oauthMu only for brief token reads and
// writes (including while dialing, from [oauthclient.SavingTokenSource]).
type Client struct {
	Integration models.Integration
	session     session.Session
	oauthToken  *oauth2.Token
	oauthMu     sync.Mutex // protects oauthToken
}

// NewClient creates an MCP session for the integration's HTTP endpoint using OAuth when
// the server requires it. Browser-based OAuth is only allowed when ctx is wrapped with
// [oauthclient.WithInteractive] (the workspace “connect” flow after the user clicks sign-in); otherwise
// interactive auth fails fast with [oauthclient.ErrOAuthInteractiveRequired].
//
// Authenticated MCP traffic uses [golang.org/x/oauth2] on the streamable transport’s HTTP client
// with [StreamableClientTransport.OAuthHandler] unset (bearer tokens are attached by oauth2.Transport).
func NewClient(ctx context.Context, integrationID ulid.ULID) (client *Client, err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.newclient",
		trace.WithAttributes(teltrace.EndeavorString("integration.id", integrationID.String())))
	defer func() { spanEnd("mcp integration connect finished", err) }()

	// Retrieve the integration from the store and create a new client.
	var integration *models.Integration
	if integration, err = gw.store.RetrieveIntegration(ctx, integrationID); err != nil {
		return nil, err
	}
	client = &Client{Integration: *integration}

	// HTTP client for this connection; record last response status for anonymous connect (401/403 → OAuth path).
	httpRecorder := newLastHTTPStatusTransport()
	httpClient := httpClientForMCPStream(httpRecorder)

	// Step 1 - Try to connect without OAuthHandler. Open servers complete here.
	// Servers that require auth return 401/403; that path ends the span as OK and does not return an error.
	anonSession, err := teltrace.RunInSpan(ctx, tracer, "mcp.integration.newclient.anonymous_try", "anonymous_try_finished",
		func(anonCtx context.Context) (*mcpsdk.ClientSession, error) {
			sess, cerr := connectStreamable(anonCtx, integration.Endpoint, httpClient)
			if cerr == nil {
				return sess, nil
			}
			if connectFailureIndicatesAuthRequired(cerr, httpRecorder) {
				return nil, nil
			}
			return nil, cerr
		})
	if err != nil {
		return nil, err
	}

	if anonSession != nil {
		// Connected: set the session pointer in the client and persist the integration as connected.
		if err = session.RunWithSessionExclusive(&client.session, func(e *session.ExclusiveSession) error {
			e.SetSession(anonSession)
			return nil
		}); err != nil {
			return nil, err
		}

		if err = persistIntegrationConnected(ctx, integrationID); err != nil {
			// Persist failed: close the session we attached so the cached client does not look connected.
			_ = session.RunWithSessionExclusive(&client.session, func(e *session.ExclusiveSession) error {
				e.CloseAndClear()
				return nil
			})
			return nil, err
		}
		return client, nil
	}

	// Step 2 — RFC 9728 / MCP protected resource metadata + auth server metadata.
	var octx oauthclient.OAuthContext
	octx, err = teltrace.RunInSpan(ctx, tracer, "mcp.oauth.resolve_service_key", "resolved oauth service key",
		func(ctx2 context.Context) (oauthclient.OAuthContext, error) {
			return oauthmcpextra.ResolveOAuthContext(ctx2, integration.Endpoint, httpClient)
		})
	if err != nil {
		return nil, err
	}

	span.SetAttributes(
		teltrace.EndeavorString("mcp.oauth.app_url", octx.ServiceKey.AppURL),
		teltrace.EndeavorString("mcp.oauth.issuer_url", octx.ServiceKey.IssuerURL),
	)

	// Callback URL for MCP integration browser OAuth (must match [IntegrationOAuthCallbackPath] route).
	var redirectURL string
	if redirectURL, err = oauthclient.RedirectURL(gw.oauthPublicOrigin, IntegrationOAuthCallbackPath); err != nil {
		return nil, err
	}
	span.SetAttributes(teltrace.EndeavorString("mcp.oauth.callback_redirect_uri", redirectURL))

	// Step 3 — dynamic registration or load stored client_id (and optional secret).
	var regApp oauthclient.RegisteredApp
	regApp, err = teltrace.RunInSpan(ctx, tracer, "mcp.oauth.registration_get_or_create", "registration resolved",
		func(regCtx context.Context) (oauthclient.RegisteredApp, error) {
			r, regErr := gw.registrationStore.GetOrCreate(regCtx, octx.ServiceKey, httpClient, octx.AuthServer.RegistrationEndpoint,
				oauthclient.RegistrationOptions{
					ClientName:  GatewayClientTitle,
					RedirectURI: redirectURL,
				})
			if regErr == nil {
				trace.SpanFromContext(regCtx).SetAttributes(
					teltrace.EndeavorString("oauth.client_id", r.ClientID),
					attribute.Bool("oauth.client_secret_present", r.ClientSecret != ""),
				)
			}
			return r, regErr
		},
		trace.WithAttributes(
			attribute.Bool("mcp.oauth.has_registration_endpoint", octx.AuthServer.RegistrationEndpoint != ""),
		),
	)

	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.oauth.registration_failed")
		return nil, err
	}

	// Step 4 — authorization code + PKCE + token exchange (blocks on redirect callback only when interactive).
	fetchCode := func(ctx2 context.Context, authURL string) (code, state string, ferr error) {
		var (
			st       string
			authHost string
		)

		// Browser OAuth is opt-in via the caller's context (see [NewClient] doc). Without it,
		// return a typed error so the authcode flow can stop instead of blocking indefinitely.
		if !oauthclient.InteractiveAllowed(ctx2) {
			return "", "", oauthclient.ErrOAuthInteractiveRequired
		}

		// Waiters are keyed by the authorize URL’s OAuth `state`; it must match what the
		// redirect callback delivers so we resume the correct in-flight grant.
		if st, ferr = oauthclient.ParseStateFromAuthorizeURL(authURL); ferr != nil {
			return "", "", ferr
		}

		gw.oauthWait.DropExpired()
		// Surface the URL to the integration OAuth job (workspace UI) and register for the
		// HTTP callback that completes the browser leg of the code exchange.
		publishOAuthAuthURL(gw, integration.ID, authURL)
		ch := gw.oauthWait.Register(st, integration.ID)
		defer gw.oauthWait.Cancel(st)

		if u, parseErr := url.Parse(authURL); parseErr == nil {
			authHost = u.Host
		}
		teltrace.AddSpanEvent(ctx2, "mcp.oauth.wait_registered",
			append(teltrace.UlidAttrs("integration.id", integration.ID),
				teltrace.EndeavorInt("oauth.state.len", len(st)),
				teltrace.EndeavorString("oauth.authorize_url.host", authHost))...)

		// Block until the browser callback completes the code exchange.
		select {
		case r := <-ch:
			if r.Err != nil {
				teltrace.AddSpanEvent(ctx2, "mcp.oauth.wait_resolved",
					teltrace.EndeavorString("mcp.oauth.wait.outcome", "waiter_error"))
				return "", "", r.Err
			}
			teltrace.AddSpanEvent(ctx2, "mcp.oauth.wait_resolved",
				teltrace.EndeavorString("mcp.oauth.wait.outcome", "code_ok"))
			return r.Code.Code, r.Code.State, nil
		case <-ctx2.Done():
			teltrace.AddSpanEvent(ctx2, "mcp.oauth.wait_resolved",
				teltrace.EndeavorString("mcp.oauth.wait.outcome", "ctx_canceled"))
			return "", "", ctx2.Err()
		}
	}

	// Perform code exchange (PKCE + token exchange).
	var ares *authcode.Result
	ares, err = teltrace.RunInSpan(ctx, tracer, "mcp.oauth.authcode_grant", "authcode grant finished",
		func(grantCtx context.Context) (*authcode.Result, error) {
			return authcode.Perform(authcode.PerformParams{
				Ctx:         grantCtx,
				HTTPClient:  httpClient,
				AuthServer:  octx.AuthServer,
				App:         regApp,
				RedirectURL: redirectURL,
				ResourceURL: octx.ServiceKey.AppURL,
				FetchCode:   fetchCode,
			})
		})

	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.oauth.authcode_failed")
		return nil, err
	}

	// Cache the token for silent reconnects and wrap it in a SavingTokenSource
	// to persist refreshed tokens.
	client.oauthMu.Lock()
	client.oauthToken = ares.Token
	client.oauthMu.Unlock()

	tokCtx := context.WithValue(ctx, oauth2.HTTPClient, httpClient)
	reuse := oauth2.ReuseTokenSource(ares.Token, ares.Config.TokenSource(tokCtx, ares.Token))
	saveWrap := oauthclient.SavingTokenSource{
		Inner: reuse,
		OnToken: func(t *oauth2.Token) {
			client.oauthMu.Lock()
			client.oauthToken = t
			client.oauthMu.Unlock()
		},
	}
	authHTTP := httpClientForMCPStream(oauth2TransportNoCancel{inner: &oauth2.Transport{
		Base:   http.DefaultTransport,
		Source: saveWrap,
	}})

	// Step 5 — connect with oauth2-backed HTTP client; no SDK OAuthHandler (bearer from Transport).
	oauthSession, err := teltrace.RunInSpan(ctx, tracer, "mcp.integration.newclient.oauth_transport", "streamable connect with oauth2 http client",
		func(oauthCtx context.Context) (*mcpsdk.ClientSession, error) {
			return connectStreamable(oauthCtx, integration.Endpoint, authHTTP)
		})
	if err != nil {
		return nil, err
	}

	// Connected: set the session pointer in the client.
	if err = session.RunWithSessionExclusive(&client.session, func(e *session.ExclusiveSession) error {
		e.SetSession(oauthSession)
		return nil
	}); err != nil {
		return nil, err
	}

	// Persist the integration as connected.
	if err = persistIntegrationConnected(ctx, integrationID); err != nil {
		// Persist failed: close the session we attached so the cached client does not look connected.
		_ = session.RunWithSessionExclusive(&client.session, func(e *session.ExclusiveSession) error {
			e.CloseAndClear()
			return nil
		})
		return nil, err
	}

	return client, nil
}

// -----------------------------------------------------------------------------
// Public: Client session lifecycle
// -----------------------------------------------------------------------------

// errNoClientSessionIfNoLive maps [session.ErrNoLiveSession] to [ErrNoClientSession].
func errNoClientSessionIfNoLive(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, session.ErrNoLiveSession) {
		return ErrNoClientSession
	}
	return err
}

// EnsureSessionHealthy pings the session and reconnects when missing or unhealthy.
func (c *Client) EnsureSessionHealthy(ctx context.Context) (err error) {
	if c == nil {
		return errors.New("mcp: nil client")
	}

	// Ping under the session read lock; missing session or ping failure → reconnect + verify ping.
	if err = c.pingSession(ctx, &mcpsdk.PingParams{}); err == nil {
		return nil
	}

	return c.repairSession(ctx)
}

// pingSession invokes [mcpsdk.ClientSession.Ping] on the current session while holding the session read lock.
func (c *Client) pingSession(ctx context.Context, params *mcpsdk.PingParams) error {
	if c == nil {
		return errors.New("mcp: nil client")
	}

	_, err := session.RunWithSessionRLock(&c.session, func(s *mcpsdk.ClientSession) (struct{}, error) {
		return struct{}{}, s.Ping(ctx, params)
	})

	return errNoClientSessionIfNoLive(err)
}

// CloseSession closes only the streamable session, leaving OAuth state intact.
func (c *Client) CloseSession() {
	if c == nil {
		return
	}

	_ = session.RunWithSessionExclusive(&c.session, func(e *session.ExclusiveSession) error {
		c.closeSession(e)
		return nil
	})
}

// ReconnectSession replaces the streamable session; auth follows the same rules as [NewClient].
func (c *Client) ReconnectSession(ctx context.Context) (err error) {
	if c == nil {
		return nil
	}

	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.reconnect_session",
		trace.WithAttributes(teltrace.EndeavorString("integration.id", c.Integration.ID.String())))
	defer func() { spanEnd("mcp integration reconnect session finished", err) }()

	return session.RunWithSessionExclusive(&c.session, func(e *session.ExclusiveSession) error {
		return c.reconnectSession(ctx, e)
	})
}

// Close closes the MCP session, clears OAuth state, and marks the integration disconnected.
func (c *Client) Close() (err error) {
	if c == nil {
		return nil
	}

	// Drop cached token so a later reconnect does not send a stale Bearer value.
	c.oauthMu.Lock()
	c.oauthToken = nil
	c.oauthMu.Unlock()

	var hadSession bool
	_ = session.RunWithSessionExclusive(&c.session, func(e *session.ExclusiveSession) error {
		hadSession = e.Session() != nil
		c.closeSession(e)
		return nil
	})

	if hadSession {
		ctx := context.Background()
		if err = gw.store.UpdateIntegrationStatus(ctx, c.Integration.ID, enum.IntegrationStatusDisconnected); err != nil {
			return err
		}
	}

	return nil
}

// -----------------------------------------------------------------------------
// Package: cached client and integration store updates
// -----------------------------------------------------------------------------

// getOrCreateIntegrationClient returns the cached integration [Client], creating it via [NewClient] if absent.
func getOrCreateIntegrationClient(ctx context.Context, integrationID ulid.ULID) (client *Client, err error) {
	if !GatewayAvailable() {
		return nil, ErrMCPShutdown
	}

	if client, err = gw.cache.GetOrCreate(integrationID, func(id ulid.ULID) (*Client, error) {
		return NewClient(ctx, id)
	}); err != nil {
		_, perr := persistIntegrationAuthRequiredIfReauth(ctx, integrationID, err)
		if perr != nil {
			return nil, errors.Join(err, perr)
		}
		return nil, err
	}

	return client, nil
}

// persistIntegrationConnected sets integration status to connected in the store.
func persistIntegrationConnected(ctx context.Context, integrationID ulid.ULID) (err error) {
	if err = gw.store.UpdateIntegrationStatus(ctx, integrationID, enum.IntegrationStatusConnected); err == nil {
		return nil
	}
	if errors.Is(err, endeavorerrs.ErrNotFound) {
		return errors.Join(ErrIntegrationNotFound, err)
	}
	return err
}

// persistIntegrationAuthRequiredIfReauth persists auth_required for reauth errors, unless OAuth connect is in flight.
func persistIntegrationAuthRequiredIfReauth(ctx context.Context, integrationID ulid.ULID, cause error) (persisted bool, persistErr error) {
	if cause == nil || !GatewayAvailable() || !refreshErrIndicatesReauth(cause) {
		return false, nil
	}

	if oauthConnectInProgress(gw, integrationID) {
		rlog.DebugAttrs(ctx, "mcp: skip marking auth_required; oauth connect job in progress",
			slog.String("integration_id", integrationID.String()))
		teltrace.AddSpanEvent(ctx, "mcp.persist_auth_required.skip_oauth_connect_busy")

		return false, nil
	}

	if persistErr = gw.store.UpdateIntegrationStatus(ctx, integrationID, enum.IntegrationStatusAuthRequired); persistErr != nil {
		return false, persistErr
	}

	return true, nil
}

// -----------------------------------------------------------------------------
// Private: Streamable MCP dial and HTTP client defaults
// -----------------------------------------------------------------------------

// connectStreamable opens a streamable MCP session to endpoint using httpClient.
func connectStreamable(ctx context.Context, endpoint string, httpClient *http.Client) (*mcpsdk.ClientSession, error) {
	t := &mcpsdk.StreamableClientTransport{
		Endpoint:   endpoint,
		HTTPClient: httpClient,
	}
	return gw.sdkClient.Connect(ctx, t, nil)
}

// oauth2TransportNoCancel wraps [*oauth2.Transport] so [*http.Client] does not call
// Transport.CancelRequest on timeouts. golang.org/x/oauth2’s CancelRequest is a no-op
// that only logs a deprecation line; cancellation is handled via request context instead.
type oauth2TransportNoCancel struct{ inner *oauth2.Transport }

func (w oauth2TransportNoCancel) RoundTrip(req *http.Request) (*http.Response, error) {
	return w.inner.RoundTrip(req)
}

// httpClientForMCPStream is the standard timeout and redirect policy for MCP streamable HTTP.
func httpClientForMCPStream(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Transport:     transport,
		CheckRedirect: nil,
		Timeout:       30 * time.Second,
	}
}

// -----------------------------------------------------------------------------
// Private: Client session (reconnect, close, repair)
// -----------------------------------------------------------------------------

// reconnectAnonymous attempts to reconnect to the MCP server without OAuth.
// Caller must hold sess’s exclusive lock via e.
func (c *Client) reconnectAnonymous(ctx context.Context, e *session.ExclusiveSession) (err error) {
	var (
		sess         *mcpsdk.ClientSession
		httpRecorder = newLastHTTPStatusTransport()
		httpClient   = httpClientForMCPStream(httpRecorder)
	)

	// No Bearer: open servers succeed here; auth-gated servers return 401 → interactive required.
	if sess, err = connectStreamable(ctx, c.Integration.Endpoint, httpClient); err != nil {
		if connectFailureIndicatesAuthRequired(err, httpRecorder) {
			return oauthclient.ErrOAuthInteractiveRequired
		}
		return err
	}

	// Attach the new streamable session; caller holds the session exclusive lock via e.
	e.SetSession(sess)
	return nil
}

// reconnectWithOAuthToken runs PRM/AS discovery and DCR on httpClient, then dials MCP with
// oauth2.Transport (base round-tripper records status for 401 classification).
// Caller must hold sess’s exclusive lock via e.
func (c *Client) reconnectWithOAuthToken(ctx context.Context, e *session.ExclusiveSession) (err error) {
	// Discovery + token refresh reuse one HTTP client (oauth2.TokenSource POSTs use oauth2.HTTPClient from ctx).
	httpRecorder := newLastHTTPStatusTransport()
	httpClient := httpClientForMCPStream(httpRecorder)

	var octx oauthclient.OAuthContext
	if octx, err = oauthmcpextra.ResolveOAuthContext(ctx, c.Integration.Endpoint, httpClient); err != nil {
		return err
	}

	var redirectURL string
	if redirectURL, err = oauthclient.RedirectURL(gw.oauthPublicOrigin, IntegrationOAuthCallbackPath); err != nil {
		return err
	}

	var regApp oauthclient.RegisteredApp
	if regApp, err = gw.registrationStore.GetOrCreate(ctx, octx.ServiceKey, httpClient, octx.AuthServer.RegistrationEndpoint,
		oauthclient.RegistrationOptions{
			ClientName:  GatewayClientTitle,
			RedirectURI: redirectURL,
		}); err != nil {
		return err
	}

	cfg := authcode.ClientOAuth2Config(octx.AuthServer, regApp, redirectURL)

	// Token may have been cleared between ReconnectSession’s hasToken check and now.
	var curTok *oauth2.Token
	c.oauthMu.Lock()
	curTok = c.oauthToken
	c.oauthMu.Unlock()
	if curTok == nil {
		return c.reconnectAnonymous(ctx, e)
	}

	// MCP requests: Bearer from oauth2.Transport; base records status for 401/403 classification.
	baseRecorder := newLastHTTPStatusTransport()
	tokCtx := context.WithValue(ctx, oauth2.HTTPClient, httpClient)
	reuse := oauth2.ReuseTokenSource(curTok, cfg.TokenSource(tokCtx, curTok))
	saveWrap := oauthclient.SavingTokenSource{
		Inner: reuse,
		OnToken: func(t *oauth2.Token) {
			c.oauthMu.Lock()
			c.oauthToken = t
			c.oauthMu.Unlock()
		},
	}
	authHTTP := httpClientForMCPStream(oauth2TransportNoCancel{inner: &oauth2.Transport{
		Base:   baseRecorder,
		Source: saveWrap,
	}})

	// New streamable session; refresh persists updated access tokens via SavingTokenSource.
	var sess *mcpsdk.ClientSession
	if sess, err = connectStreamable(ctx, c.Integration.Endpoint, authHTTP); err != nil {
		if connectFailureIndicatesAuthRequired(err, baseRecorder) {
			return oauthclient.ErrOAuthInteractiveRequired
		}
		return err
	}

	// Attach the new streamable session; caller holds the session exclusive lock via e.
	e.SetSession(sess)
	return nil
}

// closeSession closes the SDK session. Caller must already hold sess’s
// exclusive lock (for example inside [session.RunWithSessionExclusive]).
func (c *Client) closeSession(e *session.ExclusiveSession) {
	if c == nil || e == nil {
		return
	}
	e.CloseAndClear()
}

// reconnectSession replaces the streamable session. Caller must already hold
// sess’s exclusive lock via e.
func (c *Client) reconnectSession(ctx context.Context, e *session.ExclusiveSession) (err error) {
	// Close and clear any existing SDK session before dialing a replacement.
	c.closeSession(e)

	c.oauthMu.Lock()
	hasToken := c.oauthToken != nil
	c.oauthMu.Unlock()

	if hasToken {
		return c.reconnectWithOAuthToken(ctx, e)
	}

	return c.reconnectAnonymous(ctx, e)
}

// repairSession reconnects and pings; must not be called while holding sess’s exclusive lock.
func (c *Client) repairSession(ctx context.Context) (err error) {
	if c == nil {
		return errors.New("mcp: nil client")
	}

	return session.RunWithSessionExclusive(&c.session, func(e *session.ExclusiveSession) error {
		// Replace the streamable session (anonymous or OAuth) while holding the exclusive lock.
		if err = c.reconnectSession(ctx, e); err != nil {
			var persistErr error
			if _, persistErr = persistIntegrationAuthRequiredIfReauth(ctx, c.Integration.ID, err); persistErr != nil {
				return persistErr
			}
			return err
		}

		sess := e.Session()
		if sess == nil {
			return ErrNoClientSession
		}

		// Confirm the new session responds before releasing the lock.
		if err = sess.Ping(ctx, &mcpsdk.PingParams{}); err != nil {
			if _, persistErr := persistIntegrationAuthRequiredIfReauth(ctx, c.Integration.ID, err); persistErr != nil {
				return persistErr
			}
			return err
		}

		return nil
	})
}

// -----------------------------------------------------------------------------
// Private: Streamable transport failure heuristics (e.g. CallTool retry)
// -----------------------------------------------------------------------------

// transportLikelyEndedSession reports whether err likely means the streamable transport died.
func transportLikelyEndedSession(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}

	return errChainLikelyDeadTransport(err)
}

// errChainLikelyDeadTransport reports whether err’s unwrap chain looks like a transport disconnect.
func errChainLikelyDeadTransport(err error) bool {
	var walk func(error) bool
	walk = func(e error) bool {
		if e == nil {
			return false
		}

		s := e.Error()
		if strings.Contains(s, "standalone SSE stream") && strings.Contains(s, "retries") {
			return true
		}
		if strings.Contains(s, "tools/call") && strings.Contains(s, "connection closed") {
			return true
		}

		type unwrapperMulti interface{ Unwrap() []error }
		if mw, ok := e.(unwrapperMulti); ok {
			if slices.ContainsFunc(mw.Unwrap(), walk) {
				return true
			}
		}

		return walk(errors.Unwrap(e))
	}

	return walk(err)
}

// -----------------------------------------------------------------------------
// Private: HTTP status recording for anonymous MCP connect
// -----------------------------------------------------------------------------

// lastHTTPStatusTransport records the status code of the most recent HTTP response
// returned from RoundTrip (used to detect 401/403 from anonymous MCP connect).
type lastHTTPStatusTransport struct {
	base http.RoundTripper
	seen atomic.Bool
	code atomic.Int32
}

// newLastHTTPStatusTransport creates a new [lastHTTPStatusTransport] with the
// default transport.
func newLastHTTPStatusTransport() *lastHTTPStatusTransport {
	return &lastHTTPStatusTransport{base: http.DefaultTransport}
}

// RoundTrip records the HTTP status code of the most recent HTTP response returned
// from the inner [http.RoundTripper].
func (t *lastHTTPStatusTransport) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	if resp, err = base.RoundTrip(req); resp != nil {
		t.seen.Store(true)
		t.code.Store(int32(resp.StatusCode))
	}
	return resp, err
}

// lastStatusCode returns the last HTTP status code from the recorder.
func (t *lastHTTPStatusTransport) lastStatusCode() (code int, ok bool) {
	if t == nil || !t.seen.Load() {
		return 0, false
	}
	return int(t.code.Load()), true
}

// -----------------------------------------------------------------------------
// Private: Anonymous-connect auth-required detection
// -----------------------------------------------------------------------------

// connectFailureIndicatesAuthRequired checks if the recorder or the error indicates
// a streamable authentication failure.
func connectFailureIndicatesAuthRequired(err error, httpRecorder *lastHTTPStatusTransport) bool {
	if err == nil {
		return false
	}
	if code, ok := httpRecorder.lastStatusCode(); ok &&
		(code == http.StatusUnauthorized || code == http.StatusForbidden) {
		return true
	}
	// Fallback to checking the error chain for streamable authentication failures.
	return errChainIndicatesStreamableAuthFailure(err)
}

// errChainIndicatesStreamableAuthFailure checks if the error chain indicates a
// streamable authentication failure.
func errChainIndicatesStreamableAuthFailure(err error) bool {
	sufU := ": " + http.StatusText(http.StatusUnauthorized)
	sufF := ": " + http.StatusText(http.StatusForbidden)
	var walk func(error) bool
	walk = func(e error) bool {
		if e == nil {
			return false
		}
		msg := e.Error()
		if strings.HasSuffix(msg, sufU) || strings.HasSuffix(msg, sufF) {
			return true
		}
		type unwrapperMulti interface{ Unwrap() []error }
		if mw, ok := e.(unwrapperMulti); ok {
			if slices.ContainsFunc(mw.Unwrap(), walk) {
				return true
			}
		}
		return walk(errors.Unwrap(e))
	}
	return walk(err)
}

// -----------------------------------------------------------------------------
// Private: Gateway SDK — MCP server notification handlers
// -----------------------------------------------------------------------------

func toolListChangedHandler(ctx context.Context, request *mcpsdk.ToolListChangedRequest) {
	logClientRequest(ctx, request, "toolListChangedHandler")
}

func promptListChangedHandler(ctx context.Context, request *mcpsdk.PromptListChangedRequest) {
	logClientRequest(ctx, request, "promptListChangedHandler")
}

func resourceListChangedHandler(ctx context.Context, request *mcpsdk.ResourceListChangedRequest) {
	logClientRequest(ctx, request, "resourceListChangedHandler")
}

func resourceUpdatedHandler(ctx context.Context, request *mcpsdk.ResourceUpdatedNotificationRequest) {
	logClientRequest(ctx, request, "resourceUpdatedHandler")
}

func loggingMessageHandler(ctx context.Context, request *mcpsdk.LoggingMessageRequest) {
	logClientRequest(ctx, request, "loggingMessageHandler")
}

func progressNotificationHandler(ctx context.Context, request *mcpsdk.ProgressNotificationClientRequest) {
	logClientRequest(ctx, request, "progressNotificationHandler")
}

func logClientRequest[P mcpsdk.Params](ctx context.Context, request *mcpsdk.ClientRequest[P], handlerName string) {
	var (
		integrationID = ulid.Zero
		sessionID     = ""
	)

	if request.Session != nil {
		sessionID = request.Session.ID()
		if GatewayAvailable() {
			integrationID, _ = gw.cache.FindKey(func(c *Client) bool {
				return c != nil && session.SessionIDEquals(&c.session, sessionID)
			})
		}
	}

	rlog.DebugAttrs(ctx, "mcp client request "+handlerName+" called",
		slog.String("session_id", sessionID),
		slog.String("integration_id", integrationID.String()),
		slog.String("handler_name", handlerName),
		slog.Any("params", request.Params),
	)
}

// -----------------------------------------------------------------------------
// Private: Gateway SDK client construction
// -----------------------------------------------------------------------------

// newGatewayClient constructs the singleton MCP SDK gateway client (handlers + keepalive).
func newGatewayClient() *mcpsdk.Client {
	return mcpsdk.NewClient(&mcpsdk.Implementation{
		Name:    GatewayClientName,
		Title:   GatewayClientTitle,
		Version: pkg.Version(true),
	},
		&mcpsdk.ClientOptions{
			ToolListChangedHandler:      toolListChangedHandler,
			PromptListChangedHandler:    promptListChangedHandler,
			ResourceListChangedHandler:  resourceListChangedHandler,
			ResourceUpdatedHandler:      resourceUpdatedHandler,
			LoggingMessageHandler:       loggingMessageHandler,
			ProgressNotificationHandler: progressNotificationHandler,
			KeepAlive:                   gatewayMCPKeepAlive,
		},
	)
}
