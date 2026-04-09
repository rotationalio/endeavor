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
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/authcode"
	oauthmcpextra "go.rtnl.ai/endeavor/pkg/oauth/client/mcpextra"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"golang.org/x/oauth2"

	"log/slog"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"go.rtnl.ai/x/rlog"
)

const (
	GatewayClientName  = "endeavor_mcp_gateway"
	GatewayClientTitle = "Rotational Endeavor MCP Gateway (https://rotational.ai)"
)

// Client is a wrapper around the MCP SDK client session that contains the
// [models.Integration] that the client is connected to.
//
// In the MCP spec a "client session" is a connection to a single MCP server.
type Client struct {
	*mcpsdk.ClientSession
	Integration models.Integration
	oauthMu     sync.Mutex // Protects access to oauthToken.
	oauthToken  *oauth2.Token
}

// NewClient creates an MCP session for the integration's HTTP endpoint using OAuth when
// the server requires it. Browser-based OAuth is only allowed when ctx is wrapped with
// [oauthclient.WithInteractive] (the workspace “connect” flow after the user clicks sign-in); otherwise
// interactive auth fails fast with [oauthclient.ErrOAuthInteractiveRequired].
//
// Authenticated MCP traffic uses [golang.org/x/oauth2] on the streamable transport’s HTTP client
// with [StreamableClientTransport.OAuthHandler] unset (bearer tokens are attached by oauth2.Transport).
func NewClient(ctx context.Context, integrationID ulid.ULID) (*Client, error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.newclient",
		trace.WithAttributes(teltrace.EndeavorString("integration.id", integrationID.String())))
	var err error
	defer func() { spanEnd("mcp integration connect finished", err) }()

	var (
		integration *models.Integration
		session     *mcpsdk.ClientSession
	)

	// Retrieve the integration from the store and create a new client.
	if integration, err = gw.store.RetrieveIntegration(ctx, integrationID); err != nil {
		return nil, err
	}
	client := &Client{Integration: *integration}

	// HTTP client for this connection; record last response status for anonymous connect (401/403 → OAuth path).
	httpRecorder := newLastHTTPStatusTransport()
	httpClient := httpClientForMCPStream(httpRecorder)

	// Step 1 - Try to connect without OAuthHandler. Open servers complete here.
	// Servers that require auth return 401/403.
	ctxAnon, _, endAnon := teltrace.StartSpan(ctx, tracer, "mcp.integration.newclient.anonymous_try")
	session, err = connectStreamable(ctxAnon, integration.Endpoint, httpClient)
	if err == nil {
		endAnon("connected to mcp server without oauth", nil)
		client.ClientSession = session
		if err = persistIntegrationConnected(ctx, integrationID); err != nil {
			_ = client.ClientSession.Close()
			return nil, err
		}
		return client, nil
	}

	// If the error is not an authentication required error, return the error.
	if !connectFailureIndicatesAuthRequired(err, httpRecorder) {
		endAnon("connected to mcp server without oauth", err) // not auth required error
		return nil, err
	}
	endAnon("server requires oauth", nil) // auth required error; do not mark span as error

	// Step 2 — RFC 9728 / MCP protected resource metadata + auth server metadata.
	var octx oauthclient.OAuthContext
	{
		var rerr error
		ctx2, _, end2 := teltrace.StartSpan(ctx, tracer, "mcp.oauth.resolve_service_key")
		octx, rerr = oauthmcpextra.ResolveOAuthContext(ctx2, integration.Endpoint, httpClient)
		end2("resolved oauth service key", rerr)
		if rerr != nil {
			err = rerr
			return nil, rerr
		}
		span.SetAttributes(
			teltrace.EndeavorString("mcp.oauth.app_url", octx.ServiceKey.AppURL),
			teltrace.EndeavorString("mcp.oauth.issuer_url", octx.ServiceKey.IssuerURL),
		)
	}

	// Callback URL for MCP integration browser OAuth (must match [IntegrationOAuthCallbackPath] route).
	redirectURL, err := oauthclient.RedirectURL(gw.oauthPublicOrigin, IntegrationOAuthCallbackPath)
	if err != nil {
		return nil, err
	}
	span.SetAttributes(teltrace.EndeavorString("mcp.oauth.callback_redirect_uri", redirectURL))

	// Step 3 — dynamic registration or load stored client_id (and optional secret).
	var regApp oauthclient.RegisteredApp
	{
		var gerr error
		ctx3, _, end3 := teltrace.StartSpan(ctx, tracer, "mcp.oauth.registration_get_or_create",
			trace.WithAttributes(
				attribute.Bool("mcp.oauth.has_registration_endpoint", octx.AuthServer.RegistrationEndpoint != ""),
			))
		regApp, gerr = gw.registrationStore.GetOrCreate(ctx3, octx.ServiceKey, httpClient, octx.AuthServer.RegistrationEndpoint,
			oauthclient.RegistrationOptions{
				ClientName:  GatewayClientTitle,
				RedirectURI: redirectURL,
			})
		if gerr == nil {
			trace.SpanFromContext(ctx3).SetAttributes(
				teltrace.EndeavorString("oauth.client_id", regApp.ClientID),
				attribute.Bool("oauth.client_secret_present", regApp.ClientSecret != ""),
			)
		}
		end3("registration resolved", gerr)
		if gerr != nil {
			teltrace.AddSpanEvent(ctx, "mcp.oauth.registration_failed")
			return nil, gerr
		}
	}

	// Step 4 — authorization code + PKCE + token exchange (blocks on redirect callback only when interactive).
	fetchCode := func(ctx2 context.Context, authURL string) (code, state string, ferr error) {
		// Browser OAuth is opt-in via the caller's context (see [NewClient] doc). Without it,
		// return a typed error so the authcode flow can stop instead of blocking indefinitely.
		if !oauthclient.InteractiveAllowed(ctx2) {
			return "", "", oauthclient.ErrOAuthInteractiveRequired
		}
		// Waiters are keyed by the authorize URL’s OAuth `state`; it must match what the
		// redirect callback delivers so we resume the correct in-flight grant.
		st, perr := oauthclient.ParseStateFromAuthorizeURL(authURL)
		if perr != nil {
			return "", "", perr
		}
		gw.oauthWait.DropExpired()
		// Surface the URL to the integration OAuth job (workspace UI) and register for the
		// HTTP callback that completes the browser leg of the code exchange.
		publishOAuthAuthURL(gw, integration.ID, authURL)
		ch := gw.oauthWait.Register(st, integration.ID)
		defer gw.oauthWait.Cancel(st)

		authHost := ""
		if u, uerr := url.Parse(authURL); uerr == nil {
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
	{
		ctx4, _, end4 := teltrace.StartSpan(ctx, tracer, "mcp.oauth.authcode_grant")
		ares, err = authcode.Perform(authcode.PerformParams{
			Ctx:         ctx4,
			HTTPClient:  httpClient,
			AuthServer:  octx.AuthServer,
			App:         regApp,
			RedirectURL: redirectURL,
			ResourceURL: octx.ServiceKey.AppURL,
			FetchCode:   fetchCode,
		})
		end4("authcode grant finished", err)
		if err != nil {
			teltrace.AddSpanEvent(ctx, "mcp.oauth.authcode_failed")
			return nil, err
		}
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
	authHTTP := httpClientForMCPStream(&oauth2.Transport{
		Base:   http.DefaultTransport,
		Source: saveWrap,
	})

	// Step 5 — connect with oauth2-backed HTTP client; no SDK OAuthHandler (bearer from Transport).
	ctxOAuthConn, _, endOAuthConn := teltrace.StartSpan(ctx, tracer, "mcp.integration.newclient.oauth_transport")
	session, err = connectStreamable(ctxOAuthConn, integration.Endpoint, authHTTP)
	endOAuthConn("streamable connect with oauth2 http client", err)
	if err != nil {
		return nil, err
	}
	client.ClientSession = session

	if err = persistIntegrationConnected(ctx, integrationID); err != nil {
		_ = client.ClientSession.Close()
		return nil, err
	}

	return client, nil
}

// persistIntegrationConnected re-fetches the integration and sets status to connected in a short write transaction.
func persistIntegrationConnected(ctx context.Context, integrationID ulid.ULID) error {
	txn, err := gw.store.Begin(ctx, store.WriteOpts)
	if err != nil {
		return err
	}
	defer txn.Rollback()
	integration, err := txn.RetrieveIntegration(integrationID)
	if err != nil {
		return errors.Join(ErrIntegrationNotFound, err)
	}
	integration.Status = enum.IntegrationStatusConnected
	if err = txn.UpdateIntegration(integration); err != nil {
		return err
	}
	return txn.Commit()
}

// CloseSession closes the MCP streamable session only. It does not clear OAuth tokens or
// persist integration status. Used when recycling a dead session while keeping credentials
// for a silent reconnect (e.g. integration refresh).
func (c *Client) CloseSession() {
	if c == nil {
		return
	}
	if c.ClientSession == nil {
		return
	}
	_ = c.ClientSession.Close()
	c.ClientSession = nil
}

// ReconnectSession tears down the current MCP session and establishes a new one using the
// same rules as [NewClient]: anonymous connect when there is no cached token, otherwise
// OAuth metadata + registration + [oauth2.ReuseTokenSource] with the cached token.
func (c *Client) ReconnectSession(ctx context.Context) (err error) {
	if c == nil {
		return nil
	}
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.reconnect_session",
		trace.WithAttributes(teltrace.EndeavorString("integration.id", c.Integration.ID.String())))
	defer func() { spanEnd("mcp integration reconnect session finished", err) }()

	// Tear down the streamable/jsonrpc session only; keep oauthToken for silent OAuth reconnect.
	c.CloseSession()

	// Bearer path when we hold tokens, else anonymous try.
	c.oauthMu.Lock()
	hasToken := c.oauthToken != nil
	c.oauthMu.Unlock()
	if hasToken {
		return c.reconnectWithOAuthToken(ctx)
	}
	return c.reconnectAnonymous(ctx)
}

// Close closes the MCP SDK client session configured for the given [models.Integration]'s
// HTTP endpoint and ensures that the [models.Integration]'s status is updated
// to "disconnected".
func (c *Client) Close() (err error) {
	if c == nil {
		return nil
	}
	var (
		txn         txn.Txn
		integration *models.Integration
	)

	// Drop cached token so a later reconnect does not send a stale Bearer value.
	c.oauthMu.Lock()
	c.oauthToken = nil
	c.oauthMu.Unlock()

	hadSession := c.ClientSession != nil
	c.CloseSession()

	if hadSession {
		// Persist disconnected; use background ctx because callers often close from shutdown paths.
		ctx := context.Background()
		if txn, err = gw.store.Begin(ctx, store.WriteOpts); err != nil {
			return err
		}
		defer txn.Rollback()

		if integration, err = txn.RetrieveIntegration(c.Integration.ID); err != nil {
			return err
		}

		integration.Status = enum.IntegrationStatusDisconnected
		if err = txn.UpdateIntegration(integration); err != nil {
			return err
		}

		txn.Commit()
	}

	return nil
}

// connectStreamable opens a streamable MCP session to endpoint using httpClient.
func connectStreamable(ctx context.Context, endpoint string, httpClient *http.Client) (*mcpsdk.ClientSession, error) {
	t := &mcpsdk.StreamableClientTransport{
		Endpoint:   endpoint,
		HTTPClient: httpClient,
	}
	return gw.sdkClient.Connect(ctx, t, nil)
}

// httpClientForMCPStream is the standard timeout and redirect policy for MCP streamable HTTP.
func httpClientForMCPStream(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Transport:     transport,
		CheckRedirect: nil,
		Timeout:       30 * time.Second,
	}
}

// reconnectAnonymous attempts to reconnect to the MCP server without OAuth.
func (c *Client) reconnectAnonymous(ctx context.Context) error {
	// No Bearer: open servers succeed here; auth-gated servers return 401 → interactive required.
	httpRecorder := newLastHTTPStatusTransport()
	httpClient := httpClientForMCPStream(httpRecorder)
	sess, err := connectStreamable(ctx, c.Integration.Endpoint, httpClient)
	if err != nil {
		if connectFailureIndicatesAuthRequired(err, httpRecorder) {
			return oauthclient.ErrOAuthInteractiveRequired
		}
		return err
	}
	// Attach the new streamable session to the cached client.
	c.ClientSession = sess
	return nil
}

// reconnectWithOAuthToken runs PRM/AS discovery and DCR on httpClient, then dials MCP with
// oauth2.Transport (base round-tripper records status for 401 classification).
func (c *Client) reconnectWithOAuthToken(ctx context.Context) error {
	// Discovery + token refresh reuse one HTTP client (oauth2.TokenSource POSTs use oauth2.HTTPClient from ctx).
	httpRecorder := newLastHTTPStatusTransport()
	httpClient := httpClientForMCPStream(httpRecorder)

	// Resolve protected-resource + authorization-server metadata for this MCP endpoint.
	octx, err := oauthmcpextra.ResolveOAuthContext(ctx, c.Integration.Endpoint, httpClient)
	if err != nil {
		return err
	}

	// Load or create OAuth client registration (DCR) for streamable redirect_uri.
	redirectURL, err := oauthclient.RedirectURL(gw.oauthPublicOrigin, IntegrationOAuthCallbackPath)
	if err != nil {
		return err
	}

	regApp, err := gw.registrationStore.GetOrCreate(ctx, octx.ServiceKey, httpClient, octx.AuthServer.RegistrationEndpoint,
		oauthclient.RegistrationOptions{
			ClientName:  GatewayClientTitle,
			RedirectURI: redirectURL,
		})
	if err != nil {
		return err
	}

	cfg := authcode.ClientOAuth2Config(octx.AuthServer, regApp, redirectURL)

	// Token may have been cleared between ReconnectSession’s hasToken check and now.
	c.oauthMu.Lock()
	curTok := c.oauthToken
	c.oauthMu.Unlock()
	if curTok == nil {
		return c.reconnectAnonymous(ctx)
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
	authHTTP := httpClientForMCPStream(&oauth2.Transport{
		Base:   baseRecorder,
		Source: saveWrap,
	})

	// New streamable session; refresh persists updated access tokens via SavingTokenSource.
	sess, err := connectStreamable(ctx, c.Integration.Endpoint, authHTTP)
	if err != nil {
		if connectFailureIndicatesAuthRequired(err, baseRecorder) {
			return oauthclient.ErrOAuthInteractiveRequired
		}
		return err
	}
	// Attach the new streamable session to the cached client.
	c.ClientSession = sess
	return nil
}

// -----------------------------------------------------------------------------
// Helpers: HTTP response status (anonymous MCP connect)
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
func (t *lastHTTPStatusTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	resp, err := base.RoundTrip(req)
	if resp != nil {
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
// Helpers: detect auth-required failures after anonymous connect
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
// Helpers: gateway SDK client — MCP server notification handlers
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
				return c != nil && c.ClientSession != nil && c.ClientSession.ID() == sessionID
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
// Helpers: gateway SDK client — construction
// -----------------------------------------------------------------------------

// newGatewayClient returns an MCP SDK client configured as the Endeavor gateway
// client with handlers. In the MCP spec the gateway-side SDK client is a
// singleton used to connect to many different MCP servers.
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
			KeepAlive:                   0 * time.Second,
		},
	)
}
