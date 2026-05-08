package mcp_test

// OAuth + MCP end-to-end tests (in-process, no real IdP).
//
// These tests spin up a single [httptest.Server] that plays three roles at the same
// origin: (1) MCP streamable HTTP endpoint that returns 401 until a Bearer token is
// present, (2) OAuth authorization server metadata + authorize + token + DCR, and
// (3) Endeavor’s MCP integration OAuth callback path ([mcp.IntegrationOAuthCallbackPath]) so
// redirect_uri matches [config.Config.Origin].
//
// The production path under test is: anonymous MCP connect → 401 → discovery via
// [pkg/oauth/client] → DCR → authorization code + PKCE (subpackage authcode) → second
// connect with golang.org/x/oauth2 on the streamable transport (no SDK OAuthHandler)
// until [mcp.CompleteOAuthRedirect] runs (simulating the browser hitting the callback).
// PKCE (S256) is implemented on the fake token endpoint.
//
// Run: go test ./pkg/mcp -run OAuthE2E -v
//
// Requires repo layout: pkg/web/static exists (used only to satisfy [config.Config] validation).

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

// =============================================================================
// Test cases — grouped by scenario
// =============================================================================

// -----------------------------------------------------------------------------
// Happy path (full stack via workspace-style connect job)
// -----------------------------------------------------------------------------

// TestOAuthE2E_Success runs the full flow: BeginIntegrationOAuthConnect starts
// NewClient in the background with [oauthclient.WithInteractive]; the job publishes an
// authorization URL; we simulate the browser with [http.Get] (follows redirect to
// the callback); CompleteOAuthRedirect unblocks the SDK fetcher; token exchange and
// authenticated MCP initialize complete; the shared integration ends connected.
func TestOAuthE2E_Success(t *testing.T) {
	// Harness: fake IdP + MCP + callback on one origin; store holds one integration pointing at /mcp.
	id, sh, h, _ := setupOAuthE2E(t, nil)

	// Start the same background path as the workspace “connect” UI: evict cache, run NewClient with browser allowed.
	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err, "BeginIntegrationOAuthConnect should accept when no other job is running")

	// Until the SDK needs interactive auth, the job may be "running"; we wait until it publishes the IdP URL.
	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	require.Contains(t, authURL, "/authorize", "published URL should be the authorization endpoint")

	// Act as the browser: follow the redirect to our callback (GET completes with 200 from fake callback handler).
	resp, err := http.Get(authURL)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "callback handler should return 200 after CompleteOAuthRedirect")

	// Background NewClient should finish: token exchange + second MCP connect + txn commit.
	st := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "succeeded", st.Phase, st.Error)

	// Persisted integration status after successful txn commit inside NewClient.
	require.Equal(t, enum.IntegrationStatusConnected, sh.Status(), "mock store should reflect UpdateIntegrationStatus after connect")

	// Observability on the fake MCP server: we actually reached authenticated initialize (not only OAuth).
	h.mu.Lock()
	gotInit := h.gotInitRequest
	h.mu.Unlock()
	require.True(t, gotInit, "authenticated MCP initialize should have been received")
}

// TestOAuthE2E_CancelUnblocksBegin verifies [mcp.CancelIntegrationOAuthConnect] stops an
// awaiting_browser job so a new [mcp.BeginIntegrationOAuthConnect] succeeds immediately
// (no HTTP 409 / ErrOAuthConnectBusy race).
func TestOAuthE2E_CancelUnblocksBegin(t *testing.T) {
	id, _, _, _ := setupOAuthE2E(t, nil)

	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err)
	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	require.Contains(t, authURL, "/authorize")

	require.True(t, mcp.CancelIntegrationOAuthConnect(id))

	err = mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err, "after cancel, begin must not return ErrOAuthConnectBusy")

	require.True(t, mcp.CancelIntegrationOAuthConnect(id), "cleanup second in-flight job")
	// Wait for the background connect goroutine to exit before t.Cleanup(mcp.Shutdown); otherwise
	// Shutdown can nil the global gateway while NewClient still runs (-race / nil deref in CI).
	st := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "failed", st.Phase, st.Error)
}

// TestOAuthE2E_ReconnectSessionPreservesOAuth ensures [mcp.Client.ReconnectSession] rebuilds the
// streamable session using the in-memory OAuth token without [mcp.Client.Close] (which clears
// tokens and persists disconnected).
//
// Scenario: complete browser OAuth, close only the MCP session, reconnect non-interactively,
// Ping succeeds. Expected: store status remains connected.
func TestOAuthE2E_ReconnectSessionPreservesOAuth(t *testing.T) {
	// Setup — same harness as other OAuth e2e tests; one integration at the fake MCP URL.
	id, sh, _, _ := setupOAuthE2E(t, nil)

	// Exercise — full connect, then recycle session in-process (not gateway shutdown Close).
	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err)
	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	resp, err := http.Get(authURL)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	st := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "succeeded", st.Phase, st.Error)
	require.Equal(t, enum.IntegrationStatusConnected, sh.Status())

	cl := mcp.CachedClientForTest(id)
	require.NotNil(t, cl, "connected integration should have a cached client")

	ctx := context.Background()
	cl.CloseSession()
	require.NoError(t, cl.ReconnectSession(ctx))
	require.NoError(t, cl.EnsureSessionHealthy(ctx))

	// Assert — reconnect path must not write disconnected / auth_required.
	require.Equal(t, enum.IntegrationStatusConnected, sh.Status(),
		"reconnect must not persist disconnected or auth_required")
}

// TestOAuthE2E_RefreshAfterPingRejectPreservesConnected exercises integration refresh when the first
// JSON-RPC ping fails transiently (503).
//
// Expected: [mcp.IntegrationRefreshTask.Do] calls [mcp.Client.ReconnectSession], completes refresh,
// and leaves the integration connected (no auth_required, no error status).
func TestOAuthE2E_RefreshAfterPingRejectPreservesConnected(t *testing.T) {
	// Setup — harness rejects the first ping RPC with 503, then succeeds.
	id, sh, h, st := setupOAuthE2E(t, func(h *oauthE2EHarness) {
		h.pingRejectRemain = 1
	})

	// Exercise — connect, then run refresh (loads capabilities; ping/reconnect/ping path).
	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err)
	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	resp, err := http.Get(authURL)
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	stDone := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "succeeded", stDone.Phase, stDone.Error)
	require.Equal(t, enum.IntegrationStatusConnected, sh.Status())

	ctx := context.Background()
	refresh := &mcp.IntegrationRefreshTask{Store: st, IntegrationID: id}
	err = refresh.Do(ctx)
	require.NoError(t, err)

	// Assert — still connected; single 503 was consumed on first ping only.
	require.Equal(t, enum.IntegrationStatusConnected, sh.Status(),
		"refresh after one ping failure should reconnect and stay connected")

	h.mu.Lock()
	remain := h.pingRejectRemain
	h.mu.Unlock()
	require.Equal(t, 0, remain, "harness should have consumed the single ping reject")
}

// TestOAuthE2E_RefreshMarksAuthRequiredWhenAccessTokenRotated verifies that when the server
// stops accepting the cached Bearer (simulated by rotating the harness access token), refresh
// persists auth_required without calling full [mcp.Client.Close] (which would clear tokens first).
//
// Expected: [mcp.IntegrationRefreshTask.Do] returns nil and status becomes auth_required.
func TestOAuthE2E_RefreshMarksAuthRequiredWhenAccessTokenRotated(t *testing.T) {
	// Setup — happy OAuth connect, then change the token the fake MCP accepts.
	id, sh, h, st := setupOAuthE2E(t, nil)

	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err)
	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	resp, err := http.Get(authURL)
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	stDone := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "succeeded", stDone.Phase, stDone.Error)
	require.Equal(t, enum.IntegrationStatusConnected, sh.Status())

	h.mu.Lock()
	h.accessToken = "rotated-access-token"
	h.mu.Unlock()

	// Exercise — ping/reconnect sees 401; refresh commits auth_required inside open txn.
	ctx := context.Background()
	refresh := &mcp.IntegrationRefreshTask{Store: st, IntegrationID: id}
	err = refresh.Do(ctx)
	require.NoError(t, err)

	// Assert
	require.Equal(t, enum.IntegrationStatusAuthRequired, sh.Status(),
		"stale bearer after server rotation should mark auth_required")
}

// TestOAuthE2E_RefreshSkipsAuthRequiredDuringBrowserOAuth guards against a regression where
// [mcp.IntegrationRefreshTask] would mark an integration auth_required while a workspace OAuth
// connect job is still in flight (refresh exits early when an interactive connect job is running).
// Expected: [mcp.IntegrationRefreshTask.Do] while the job awaits the browser must not set
// [go.rtnl.ai/endeavor/pkg/enum.IntegrationStatusAuthRequired] on the shared integration; after
// simulating the browser GET to the authorize URL, the connect job reaches phase succeeded before teardown.
//
// Real [mcp.BeginIntegrationOAuthConnect] is safe here: refresh returns before [cache.SafeMap.GetOrCreate],
// so it does not block on the mutex held during interactive [NewClient]. We finish the OAuth flow
// afterward so the background goroutine exits before test cleanup.
func TestOAuthE2E_RefreshSkipsAuthRequiredDuringBrowserOAuth(t *testing.T) {
	// Harness: same as success path; connect job will block at authorize until we simulate the browser.
	id, sh, _, st := setupOAuthE2E(t, nil)

	// Start workspace-style OAuth connect; wait until the job publishes the IdP URL (phase awaiting_browser).
	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err)
	authURL := waitOAuthAuthURL(t, id, 15*time.Second)

	// While the connect goroutine still holds the interactive path, refresh must exit early and not flip status to auth_required.
	ctx := context.Background()
	refresh := &mcp.IntegrationRefreshTask{Store: st, IntegrationID: id}
	err = refresh.Do(ctx)
	require.NoError(t, err)
	require.NotEqual(t, enum.IntegrationStatusAuthRequired, sh.Status(),
		"refresh must not mark auth_required while oauth connect job awaits browser")

	// Finish OAuth like TestOAuthE2E_Success so the background NewClient can exit cleanly before test teardown.
	resp, err := http.Get(authURL)
	require.NoError(t, err)
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	stDone := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "succeeded", stDone.Phase, stDone.Error)
}

// TestOAuthE2E_RefreshMarksAuthRequiredWithoutOAuthJob ensures we still persist auth_required when
// there is no in-flight connect job (guards against skipping the mark unconditionally).
// Expected: [mcp.IntegrationRefreshTask.Do] completes without error and the shared integration’s
// status becomes [go.rtnl.ai/endeavor/pkg/enum.IntegrationStatusAuthRequired] because OAuth is required and no workspace connect job is active.
func TestOAuthE2E_RefreshMarksAuthRequiredWithoutOAuthJob(t *testing.T) {
	// Setup — fake MCP + IdP; no BeginIntegrationOAuthConnect, so refresh does not early-exit for an in-flight connect job.
	id, sh, _, st := setupOAuthE2E(t, nil)

	// Exercise — refresh uses NewClient without [oauthclient.WithInteractive]; the server requires OAuth, so the task persists auth_required.
	ctx := context.Background()
	refresh := &mcp.IntegrationRefreshTask{Store: st, IntegrationID: id}
	err := refresh.Do(ctx)

	// Assert — status flip is the signal under test (not a successful connect).
	require.NoError(t, err)
	require.Equal(t, enum.IntegrationStatusAuthRequired, sh.Status(),
		"refresh should mark auth_required when interactive OAuth is required and no connect job is active")
}

// TestOAuthE2E_RefreshPersistsRegRequiredWithoutDCR ensures refresh marks reg_required when the
// IdP metadata omits dynamic client registration and no stored client exists.
func TestOAuthE2E_RefreshPersistsRegRequiredWithoutDCR(t *testing.T) {
	id, sh, _, st := setupOAuthE2E(t, func(h *oauthE2EHarness) {
		h.omitRegistrationEndpoint = true
	})

	ctx := context.Background()
	refresh := &mcp.IntegrationRefreshTask{Store: st, IntegrationID: id}
	err := refresh.Do(ctx)
	require.NoError(t, err)
	require.Equal(t, enum.IntegrationStatusRegRequired, sh.Status(),
		"refresh should mark reg_required when OAuth needs a client but DCR is unavailable")
}

// TestOAuthE2E_OAuthConnectPersistsRegRequiredWithoutDCR ensures the workspace
// OAuth connect job persists [enum.IntegrationStatusRegRequired] when
// registration_endpoint is absent (production passes allowOAuthUpdate for this
// failure).
func TestOAuthE2E_OAuthConnectPersistsRegRequiredWithoutDCR(t *testing.T) {
	id, sh, _, _ := setupOAuthE2E(t, func(h *oauthE2EHarness) {
		h.omitRegistrationEndpoint = true
	})

	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err)

	stDone := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "failed", stDone.Phase, stDone.Error)
	require.Equal(t, enum.IntegrationStatusRegRequired, sh.Status(),
		"oauth connect job should persist reg_required when client registration is required but DCR is missing")
}

// -----------------------------------------------------------------------------
// Authorization server / IdP failure modes
// -----------------------------------------------------------------------------

// TestOAuthE2E_AccessDeniedRedirect simulates the user denying consent at the IdP:
// /authorize redirects to redirect_uri with error=access_denied. The blocked
// fetcher receives an error and the connect job should end in phase "failed".
func TestOAuthE2E_AccessDeniedRedirect(t *testing.T) {
	// Harness: same as success, but /authorize redirects with OAuth error instead of a code.
	id, sh, _, _ := setupOAuthE2E(t, func(h *oauthE2EHarness) {
		h.authorizeErr = "access_denied"
	})

	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err, "job should start; failure comes later from IdP redirect")

	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	require.Contains(t, authURL, "/authorize", "we still reach the authorize step before the user denies")

	// Browser hits authorize → 302 to redirect_uri?error=access_denied&state=… → callback calls CompleteOAuthRedirect with oauthErr set.
	resp, err := http.Get(authURL)
	require.NoError(t, err, "redirect chain to localhost callback should succeed")
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "fake callback returns 200 after signaling the waiter (same as success path)")

	// Fetcher unblocks with an error; NewClient returns; runIntegrationOAuthConnect marks the job failed.
	st := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "failed", st.Phase, "connect job should end failed when IdP denies")
	require.NotEmpty(t, st.Error, "UI/API should get a human-readable failure reason")
	require.NotEqual(t, enum.IntegrationStatusConnected, sh.Status(), "txn must not commit success path")
}

// TestOAuthE2E_TokenExchangeFails keeps the authorize redirect happy but makes
// POST /token return 400 after PKCE checks. The SDK fails after the callback
// delivered a code, so the user-visible job should still end "failed".
func TestOAuthE2E_TokenExchangeFails(t *testing.T) {
	// Harness: authorize + callback behave normally; POST /token returns 400 after PKCE validation.
	id, sh, _, _ := setupOAuthE2E(t, func(h *oauthE2EHarness) {
		h.tokenFail = true
	})

	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err, "job should start; token endpoint failure happens after callback")

	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	require.Contains(t, authURL, "/authorize", "OAuth flow should reach authorize before token exchange")

	// Simulate browser through redirect: code hits callback, fetcher gets AuthorizationResult, SDK then POSTs to /token.
	resp, err := http.Get(authURL)
	require.NoError(t, err, "redirect to callback should complete")
	_ = resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode, "callback completes; failure is not at HTTP callback layer")

	// exchangeAuthorizationCode in the SDK fails; background NewClient errors; job phase becomes failed.
	st := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "failed", st.Phase, "SDK token exchange failure should surface as failed job")
	require.NotEmpty(t, st.Error, "operator should see that connect did not succeed")
	require.NotEqual(t, enum.IntegrationStatusConnected, sh.Status(), "no successful connect commit")
}

// -----------------------------------------------------------------------------
// Callback / redirect edge cases (still using BeginIntegrationOAuthConnect)
// -----------------------------------------------------------------------------

// TestOAuthE2E_CallbackStateMismatch calls [mcp.CompleteOAuthRedirect] with a code
// but a ?state= value that does not match the OAuth state registered for the wait
// entry (simulates a broken or malicious IdP redirect).
func TestOAuthE2E_CallbackStateMismatch(t *testing.T) {
	// Harness: default happy IdP; we bypass the real redirect and invoke CompleteOAuthRedirect like a buggy gateway would.
	id, sh, _, _ := setupOAuthE2E(t, nil)

	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err, "fetcher must block waiting for callback so we can inject a bad redirect")

	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	u, err := url.Parse(authURL)
	require.NoError(t, err)
	// Value the gateway extracted from the authorize URL and used as the wait-map key (see parseOAuthStateFromAuthorizeURL).
	registeredState := u.Query().Get("state")
	require.NotEmpty(t, registeredState, "SDK always puts state on the authorize URL")

	// Real callback would send ?state= matching the wait entry; here code and state query disagree with registration rules.
	_, ok, err := mcp.CompleteOAuthRedirect(registeredState, "some-code", "wrong-state", "")
	require.NoError(t, err, "IdP/user errors return nil err after notifying the fetcher")
	require.False(t, ok)

	// Fetcher receives error; NewClient fails; job reports failed; no DB commit to connected.
	st := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "failed", st.Phase, "state mismatch should fail the connect job")
	require.NotEmpty(t, st.Error, "failure reason should propagate to IntegrationOAuthConnectStatus")
	require.NotEqual(t, enum.IntegrationStatusConnected, sh.Status(), "integration must stay disconnected")
}

// TestOAuthE2E_CallbackMissingCode invokes the callback with a valid state but an
// empty authorization code (IdP bug or truncated redirect).
func TestOAuthE2E_CallbackMissingCode(t *testing.T) {
	// Harness: default; we synthesize a callback that has state but no code (truncated redirect, IdP bug, etc.).
	id, sh, _, _ := setupOAuthE2E(t, nil)

	err := mcp.BeginIntegrationOAuthConnect(context.Background(), id)
	require.NoError(t, err, "need an active OAuth wait entry")

	authURL := waitOAuthAuthURL(t, id, 15*time.Second)
	u, err := url.Parse(authURL)
	require.NoError(t, err)
	state := u.Query().Get("state")
	require.NotEmpty(t, state, "state must match the registered waiter")

	// completeOAuthCallbackWait treats empty code like a failed authorization and notifies the channel with an error.
	_, ok, err := mcp.CompleteOAuthRedirect(state, "", state, "")
	require.NoError(t, err, "notify-only callback outcomes: err is for the fetcher, not CompleteOAuthRedirect")
	require.False(t, ok)

	st := waitOAuthConnectDone(t, id, 15*time.Second)
	require.Equal(t, "failed", st.Phase, "missing code must not complete connect")
	require.NotEmpty(t, st.Error)
	require.NotEqual(t, enum.IntegrationStatusConnected, sh.Status(), "no successful txn commit")
}

// -----------------------------------------------------------------------------
// Direct [mcp.NewClient] — context and interactive policy
// -----------------------------------------------------------------------------

// TestOAuthE2E_ContextCanceledAtStart ensures work aborts when the caller context
// is already canceled before [mcp.NewClient] runs (e.g. request scoped ctx torn down).
// Note: a short [context.WithTimeout] around the full connect is not guaranteed to
// unblock the OAuth fetcher before the callback wait; the SDK’s inner context wiring
// does not always match that expectation, so we use explicit cancel here.
func TestOAuthE2E_ContextCanceledAtStart(t *testing.T) {
	// Harness: full stack available; we only care that NewClient observes cancellation immediately (no hanging job).
	id, _, _, _ := setupOAuthE2E(t, nil)

	// Browser OAuth would be allowed if the context were live; cancel before any work so store/network sees ctx.Done early.
	ctx, cancel := context.WithCancel(oauthclient.WithInteractive(context.Background()))
	cancel()

	// Synchronous path (no BeginIntegrationOAuthConnect): should return quickly with context.Canceled from Begin or first child op.
	_, err := mcp.NewClient(ctx, id)
	require.Error(t, err, "canceled ctx should fail the connect path")
	require.ErrorIs(t, err, context.Canceled, "first cancellation boundary should propagate context.Canceled")
}

// TestOAuthE2E_InteractiveRequiredWithoutBrowser calls [mcp.NewClient] without
// [oauthclient.WithInteractive]. After anonymous 401 and discovery, the authorization
// code fetcher must refuse to block and return [oauthclient.ErrOAuthInteractiveRequired].
func TestOAuthE2E_InteractiveRequiredWithoutBrowser(t *testing.T) {
	// Harness: server requires auth; discovery and DCR succeed; interactive step is gated by oauthclient.InteractiveAllowed(ctx).
	id, _, _, _ := setupOAuthE2E(t, nil)

	// Step 1 — anonymous streamable connect returns 401 (no Bearer), which triggers the OAuth branch in NewClient.
	// Step 2 — OAuth discovery + registration run against the fake .well-known + /register.
	// Step 3 — second connect calls the fetcher; without oauthclient.WithInteractive it must not block on the callback wait map.
	_, err := mcp.NewClient(context.Background(), id)
	require.Error(t, err, "connect cannot succeed without either tokens or interactive approval")
	require.ErrorIs(t, err, oauthclient.ErrOAuthInteractiveRequired, "must not hang waiting for callback without oauthclient.WithInteractive")
}

// -----------------------------------------------------------------------------
// Gateway callback API alone
// -----------------------------------------------------------------------------

// TestOAuthE2E_CompleteOAuthRedirectUnknownState exercises [mcp.CompleteOAuthRedirect]
// when no fetcher has registered a wait for that state (expired, typo, or double submit).
func TestOAuthE2E_CompleteOAuthRedirectUnknownState(t *testing.T) {
	// Initialize global gateway so CompleteOAuthRedirect does not return ErrMCPShutdown; no BeginIntegrationOAuthConnect, so no wait entry.
	id, _, _, _ := setupOAuthE2E(t, nil)
	_ = id

	// Production: user hits /v1/oauth/callback/mcp with a state that was never registered (expired, typo, or tab replay).
	_, ok, err := mcp.CompleteOAuthRedirect("not-a-registered-state", "x", "x", "")
	require.Error(t, err, "callback handler should reject unknown state so the HTTP layer can return 400")
	require.False(t, ok)
	require.Contains(t, err.Error(), "unknown or expired state", "stable substring for operators and tests")
}

// =============================================================================
// Test helpers — harness, config, fixtures, polling
// =============================================================================
//
// Everything below supports the tests above: fake HTTP surface, valid global
// [config.Config], mock store + txn stubs, and small wait loops for async connect jobs.

const (
	mcpSessionIDHeader       = "Mcp-Session-Id"
	mcpProtocolVersionHeader = "Mcp-Protocol-Version"
)

// oauthE2EHarness is the in-memory fake: one [httptest.Server] muxes MCP, OAuth, and callback.
type oauthE2EHarness struct {
	t   *testing.T
	srv *httptest.Server

	accessToken  string
	authCode     string
	tokenFail    bool
	authorizeErr string

	mu                  sync.Mutex
	mcpSessionID        string
	gotInitRequest      bool
	codeChallengeByCode map[string]string // fixed auth code -> PKCE S256 challenge from /authorize
	// pingRejectRemain: first N "ping" JSON-RPC calls return 503 (simulate dead session).
	pingRejectRemain int
	// omitRegistrationEndpoint: AS metadata has no registration_endpoint (no DCR).
	omitRegistrationEndpoint bool
}

// mcpEndpoint is the streamable MCP URL on the harness server (same origin as [config.Config.Origin]).
func (h *oauthE2EHarness) mcpEndpoint() string {
	return strings.TrimSuffix(h.srv.URL, "/") + "/mcp"
}

// serveHTTP dispatches by path; same origin as [config.Config.Origin] so redirect_uri matches DCR.
func (h *oauthE2EHarness) serveHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == mcp.IntegrationOAuthCallbackPath:
		h.serveCallback(w, r)
		return
	case strings.HasPrefix(r.URL.Path, "/.well-known/"):
		h.serveWellKnown(w, r)
		return
	case r.URL.Path == "/mcp":
		h.serveMCP(w, r)
		return
	case r.URL.Path == "/authorize":
		h.serveAuthorize(w, r)
		return
	case r.URL.Path == "/token":
		h.serveToken(w, r)
		return
	case r.URL.Path == "/register":
		h.serveRegister(w, r)
		return
	default:
		http.NotFound(w, r)
	}
}

// serveCallback mimics the production HTTP handler: query params → [mcp.CompleteOAuthRedirect].
// On success (waiter notified, no handler error) it responds 200 with body "ok"; unknown or expired
// state yields 400 with the error text (matches how tests assert callback behavior).
func (h *oauthE2EHarness) serveCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	_, _, err := mcp.CompleteOAuthRedirect(q.Get("state"), q.Get("code"), q.Get("state"), q.Get("error"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "ok")
}

// serveWellKnown returns RFC 9728-style PRM and authorization server metadata (incl. PKCE).
func (h *oauthE2EHarness) serveWellKnown(w http.ResponseWriter, r *http.Request) {
	base := strings.TrimSuffix(h.srv.URL, "/")
	mcpURL := base + "/mcp"
	switch r.URL.Path {
	case "/.well-known/oauth-protected-resource/mcp":
		prm := map[string]any{
			"resource":                 mcpURL,
			"authorization_servers":    []string{base},
			"scopes_supported":         []string{"mcp.read"},
			"bearer_methods_supported": []string{"header"},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(prm)
	case "/.well-known/oauth-authorization-server":
		asm := map[string]any{
			"issuer":                                base,
			"authorization_endpoint":                base + "/authorize",
			"token_endpoint":                        base + "/token",
			"token_endpoint_auth_methods_supported": []string{"none", "client_secret_post"},
			"scopes_supported":                      []string{"mcp.read"},
			"code_challenge_methods_supported":      []string{"S256"},
		}
		if !h.omitRegistrationEndpoint {
			asm["registration_endpoint"] = base + "/register"
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(asm)
	default:
		http.NotFound(w, r)
	}
}

// serveAuthorize records PKCE code_challenge for the fixed auth code, then redirects to redirect_uri.
func (h *oauthE2EHarness) serveAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	redirectURI := q.Get("redirect_uri")
	state := q.Get("state")
	challenge := q.Get("code_challenge")
	if redirectURI == "" || state == "" {
		http.Error(w, "missing redirect_uri or state", http.StatusBadRequest)
		return
	}
	if challenge != "" {
		h.mu.Lock()
		if h.codeChallengeByCode == nil {
			h.codeChallengeByCode = make(map[string]string)
		}
		h.codeChallengeByCode[h.authCode] = challenge
		h.mu.Unlock()
	}
	u, err := url.Parse(redirectURI)
	if err != nil {
		http.Error(w, "bad redirect_uri", http.StatusBadRequest)
		return
	}
	q2 := u.Query()
	if h.authorizeErr != "" {
		q2.Set("error", h.authorizeErr)
		q2.Set("state", state)
	} else {
		q2.Set("code", h.authCode)
		q2.Set("state", state)
	}
	u.RawQuery = q2.Encode()
	http.Redirect(w, r, u.String(), http.StatusFound)
}

// serveToken validates PKCE then optionally fails token issue (tokenFail).
func (h *oauthE2EHarness) serveToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.FormValue("grant_type") != "authorization_code" {
		http.Error(w, "grant_type", http.StatusBadRequest)
		return
	}
	code := r.FormValue("code")
	if code != h.authCode {
		http.Error(w, "code", http.StatusBadRequest)
		return
	}
	verifier := r.FormValue("code_verifier")
	h.mu.Lock()
	challenge := h.codeChallengeByCode[code]
	fail := h.tokenFail
	h.mu.Unlock()
	if !pkceS256Valid(verifier, challenge) {
		http.Error(w, "pkce", http.StatusBadRequest)
		return
	}
	if fail {
		http.Error(w, "token denied", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token": h.accessToken,
		"token_type":   "Bearer",
		"expires_in":   3600,
	})
}

// serveRegister is a minimal RFC 7591-style success (public client, no secret).
func (h *oauthE2EHarness) serveRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"client_id":                  "e2e-mock-client",
		"token_endpoint_auth_method": "none",
		"client_id_issued_at":        time.Now().Unix(),
	})
}

// serveMCP implements just enough streamable MCP for connect: 401 without Bearer,
// then initialize / notifications/initialized / SSE GET / DELETE session.
func (h *oauthE2EHarness) serveMCP(w http.ResponseWriter, r *http.Request) {
	authz := r.Header.Get("Authorization")
	if !strings.HasPrefix(authz, "Bearer ") || strings.TrimSpace(strings.TrimPrefix(authz, "Bearer ")) == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	tok := strings.TrimSpace(strings.TrimPrefix(authz, "Bearer "))
	if tok != h.accessToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	switch r.Method {
	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var wire struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(body, &wire); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		switch wire.Method {
		case "initialize":
			var params struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(wire.Params, &params)
			pv := params.ProtocolVersion
			if pv == "" {
				pv = "2025-11-25"
			}
			result := map[string]any{
				"protocolVersion": pv,
				"capabilities": map[string]any{
					"tools":       map[string]any{"listChanged": false},
					"logging":     map[string]any{},
					"completions": map[string]any{},
				},
				"serverInfo": map[string]any{"name": "oauth-e2e", "version": "1.0"},
			}
			resp := map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(wire.ID),
				"result":  result,
			}
			out, _ := json.Marshal(resp)
			h.mu.Lock()
			h.mcpSessionID = "e2e-session"
			h.gotInitRequest = true
			h.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set(mcpSessionIDHeader, "e2e-session")
			w.Header().Set(mcpProtocolVersionHeader, pv)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(out)

		case "notifications/initialized":
			sess := r.Header.Get(mcpSessionIDHeader)
			if sess != "e2e-session" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			pv := r.Header.Get(mcpProtocolVersionHeader)
			if pv == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusAccepted)

		case "ping":
			sess := r.Header.Get(mcpSessionIDHeader)
			if sess != "e2e-session" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			h.mu.Lock()
			reject := h.pingRejectRemain > 0
			if reject {
				h.pingRejectRemain--
			}
			h.mu.Unlock()
			if reject {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			resp := map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(wire.ID),
				"result":  map[string]any{},
			}
			out, _ := json.Marshal(resp)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(out)

		case "tools/list":
			sess := r.Header.Get(mcpSessionIDHeader)
			if sess != "e2e-session" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			result := map[string]any{"tools": []any{}}
			resp := map[string]any{
				"jsonrpc": "2.0",
				"id":      json.RawMessage(wire.ID),
				"result":  result,
			}
			out, _ := json.Marshal(resp)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(out)

		default:
			http.Error(w, "unknown method", http.StatusBadRequest)
		}

	case http.MethodGet:
		if r.Header.Get(mcpSessionIDHeader) != "e2e-session" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, ":ping\n\n")

	case http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "method", http.StatusMethodNotAllowed)
	}
}

// pkceS256Valid checks RFC 7636 S256: BASE64URL-ENCODE(SHA256(verifier)) == challenge.
func pkceS256Valid(verifier, challenge string) bool {
	if verifier == "" || challenge == "" {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	expect := base64.RawURLEncoding.EncodeToString(sum[:])
	return expect == challenge
}

// oauthE2ETestConfig builds a fully validated [config.Config] rooted at the httptest server URL.
// Origin and AllowOrigins both use that URL so CORS and CookieDomains match the test server.
// Static files root must exist on disk because [config.Config.Mark] validates it when Serve is true.
func oauthE2ETestConfig(t *testing.T, origin string) config.Config {
	t.Helper()
	c := conftest.Config()
	c.Origin = origin
	c.AllowOrigins = []string{origin}
	require.NoError(t, config.Set(c), "error while setting config")
	return c
}

// oauthE2ESharedIntegration is the single integration row backing [setupOAuthE2E] mock store hooks.
// It owns a mutex so concurrent OAuth connect goroutines and test assertions do not race on Status.
type oauthE2ESharedIntegration struct {
	mu    sync.Mutex
	model *models.Integration
}

func (s *oauthE2ESharedIntegration) Status() enum.IntegrationStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.model.Status
}

// setupOAuthE2E wires globals for one test: [config.Set] before [mcp.Initialize] (critical —
// the first [config.Get] inside Initialize must see a marked config, not env [config.New]),
// a [radish.TaskManager] instance (not started — these tests do not run [mcp.Start]),
// mock store with shared integration, and the harness server.
//
// mutate tweaks harness fields (e.g. authorizeErr, tokenFail) before the server starts.
func setupOAuthE2E(t *testing.T, mutate func(*oauthE2EHarness)) (
	integrationID ulid.ULID,
	sh *oauthE2ESharedIntegration,
	h *oauthE2EHarness,
	st *mock.Store,
) {
	t.Helper()

	h = &oauthE2EHarness{
		t:           t,
		accessToken: "e2e-access-token",
		authCode:    "e2e-auth-code",
	}
	if mutate != nil {
		mutate(h)
	}

	h.srv = httptest.NewServer(http.HandlerFunc(h.serveHTTP))
	t.Cleanup(h.srv.Close)

	// Origin must equal this server so redirect_uri from DCR matches where we serve mcp.IntegrationOAuthCallbackPath.
	_ = oauthE2ETestConfig(t, strings.TrimSuffix(h.srv.URL, "/"))

	// TaskManager is stored on the gateway for production [mcp.Start] (refresh controller).
	// These tests never call Start or Queue work; starting workers here races with t.Cleanup(qm.Stop)
	// under -race when a test body returns immediately (e.g. CompleteOAuthRedirectUnknownState).
	qm, err := radish.New(radish.WithWorkers(1), radish.WithQueueSize(8))
	require.NoError(t, err, "radish.New for Initialize(store, queue)")
	t.Cleanup(qm.Stop)

	integrationID = ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	sh = &oauthE2ESharedIntegration{}
	sh.model = &models.Integration{
		BaseModel: models.BaseModel{ID: integrationID},
		Endpoint:  h.mcpEndpoint(),
		Status:    enum.IntegrationStatusDisconnected,
		Name:      "oauth-e2e",
	}

	st, err = mock.Open(nil)
	require.NoError(t, err)
	st.OnRetrieveIntegration = func(_ context.Context, id ulid.ULID) (*models.Integration, error) {
		sh.mu.Lock()
		defer sh.mu.Unlock()
		if sh.model == nil || sh.model.ID != id {
			return nil, mcp.ErrIntegrationNotFound
		}
		cp := *sh.model
		return &cp, nil
	}
	st.OnUpdateIntegrationStatus = func(_ context.Context, id ulid.ULID, status enum.IntegrationStatus) error {
		sh.mu.Lock()
		defer sh.mu.Unlock()
		if sh.model == nil || sh.model.ID != id {
			return mcp.ErrIntegrationNotFound
		}
		sh.model.Status = status
		return nil
	}
	st.OnAtomicUpdateIntegrationStatus = func(_ context.Context, id ulid.ULID, expect, next enum.IntegrationStatus) error {
		sh.mu.Lock()
		defer sh.mu.Unlock()
		if sh.model == nil || sh.model.ID != id {
			return errors.ErrNotFound
		}
		if sh.model.Status != expect {
			return errors.ErrIntegrationStatusMismatch
		}
		sh.model.Status = next
		return nil
	}
	st.OnBegin = func(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
		if opts == nil {
			opts = &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted}
		}
		tx := mock.NewTx(opts)
		tx.OnListMCPTools = func(ulid.ULID, *models.ULIDCursor) (*models.MCPToolPage, error) {
			return &models.MCPToolPage{}, nil
		}
		tx.OnListMCPResources = func(ulid.ULID, *models.ULIDCursor) (*models.MCPResourcePage, error) {
			return &models.MCPResourcePage{}, nil
		}
		tx.OnListMCPPrompts = func(ulid.ULID, *models.ULIDCursor) (*models.MCPPromptPage, error) {
			return &models.MCPPromptPage{}, nil
		}
		tx.OnRetrieveIntegration = func(id ulid.ULID) (*models.Integration, error) {
			sh.mu.Lock()
			defer sh.mu.Unlock()
			if sh.model == nil || sh.model.ID != id {
				return nil, mcp.ErrIntegrationNotFound
			}
			cp := *sh.model
			return &cp, nil
		}
		tx.OnUpdateIntegration = func(u *models.Integration) error {
			sh.mu.Lock()
			defer sh.mu.Unlock()
			if sh.model == nil || sh.model.ID != u.ID {
				return mcp.ErrIntegrationNotFound
			}
			*sh.model = *u
			return nil
		}
		tx.OnUpdateIntegrationStatus = func(id ulid.ULID, status enum.IntegrationStatus) error {
			sh.mu.Lock()
			defer sh.mu.Unlock()
			if sh.model == nil || sh.model.ID != id {
				return mcp.ErrIntegrationNotFound
			}
			sh.model.Status = status
			return nil
		}
		tx.OnAtomicUpdateIntegrationStatus = func(id ulid.ULID, expect, next enum.IntegrationStatus) error {
			sh.mu.Lock()
			defer sh.mu.Unlock()
			if sh.model == nil || sh.model.ID != id {
				return errors.ErrNotFound
			}
			if sh.model.Status != expect {
				return errors.ErrIntegrationStatusMismatch
			}
			sh.model.Status = next
			return nil
		}
		return tx, nil
	}

	// Initialize reads config.Origin for oauth redirect and registers the gateway singleton used by NewClient.
	mcp.Initialize(st, qm)
	t.Cleanup(mcp.Shutdown)

	return integrationID, sh, h, st
}

// waitOAuthAuthURL polls [mcp.IntegrationOAuthConnectStatus] until AuthorizationURL is non-empty
// (the connect job moved to awaiting_browser after the SDK published the IdP URL), or the phase is
// already "failed" (fail fast with the job error), or the deadline passes (fatal).
func waitOAuthAuthURL(t *testing.T, id ulid.ULID, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		st := mcp.IntegrationOAuthConnectStatus(context.Background(), id)

		// Stop early: authorize URL is ready for the test “browser” to GET.
		if st.AuthorizationURL != "" {
			return st.AuthorizationURL
		}

		// Stop early: job failed before publishing a URL (avoids spinning until timeout).
		if st.Phase == "failed" {
			t.Fatalf("oauth job failed: %s", st.Error)
		}

		// Small sleep: status is updated asynchronously by the background NewClient goroutine.
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timeout waiting for authorization_url")
	return ""
}

// waitOAuthConnectDone polls until the background [mcp.NewClient] started by
// [mcp.BeginIntegrationOAuthConnect] reaches a terminal job phase: "succeeded" (happy path:
// tokens exchanged, integration may be connected in the store) or "failed" (Error set for APIs/UI).
// It fatals if neither phase appears before timeout.
func waitOAuthConnectDone(t *testing.T, id ulid.ULID, timeout time.Duration) mcp.OAuthConnectStatus {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		st := mcp.IntegrationOAuthConnectStatus(context.Background(), id)

		// Terminal phases: background goroutine from BeginIntegrationOAuthConnect has finished.
		if st.Phase == "succeeded" || st.Phase == "failed" {
			return st
		}

		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timeout waiting for oauth connect terminal phase")
	return mcp.OAuthConnectStatus{}
}
