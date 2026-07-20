package mcp

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"go.opentelemetry.io/otel/trace"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// -----------------------------------------------------------------------------
// OAuth integration — public API
// -----------------------------------------------------------------------------

// OAuth phase strings (used in the workspace/tools/oclient.html template).
const (
	OAuthPhaseIdle            = "idle"
	OAuthPhaseRunning         = "running"
	OAuthPhaseAwaitingBrowser = "awaiting_browser"
	OAuthPhaseSucceeded       = "succeeded"
	OAuthPhaseFailed          = "failed"
)

const oauthCancelWaitTimeout = 5 * time.Second

// IntegrationOAuthCallbackPath is the URL path (under the app’s public origin) used as
// redirect_uri for MCP integration browser Oclient. It must match the unauthenticated route
// registered by the HTTP server ([pkg/server/routes.go]).
const IntegrationOAuthCallbackPath = "/v2/oauth/callback/mcp"

// OAuthConnectStatus is returned by [IntegrationOAuthConnectStatus] for JSON APIs.
type OAuthConnectStatus struct {
	Phase            string `json:"phase"`
	AuthorizationURL string `json:"authorization_url,omitempty"`
	Error            string `json:"error,omitempty"`
}

// BeginIntegrationOAuthConnect evicts the cached MCP client and runs [NewClient] with
// [oauthclient.WithInteractive] in a background goroutine.
func BeginIntegrationOAuthConnect(ctx context.Context, integrationID ulid.ULID) (err error) {
	ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.oauth_connect.begin",
		trace.WithAttributes(attrs.ULID(resource.Integration, integrationID)))
	defer func() { spanEnd("integration oauth connect job started", err) }()

	gw, ok := SnapshotGateway()
	if !ok {
		return ErrMCPShutdown
	}
	idStr := integrationID.String()

	// Check if there is a running or awaiting browser OAuth connect job for
	// this integration.
	if v, ok := gw.oauthConnectJobs.Load(idStr); ok {
		j := v.(*oauthConnectJob)
		j.mu.Lock()
		ph := j.phase
		j.mu.Unlock()

		if ph == OAuthPhaseRunning || ph == OAuthPhaseAwaitingBrowser {
			return ErrOAuthConnectBusy
		}
		gw.oauthConnectJobs.CompareAndDelete(idStr, v)
	}

	// Create a new job with a cancelable context so [CancelIntegrationOAuthConnect] can unblock
	// an abandoned browser flow and allow a fresh [BeginIntegrationOAuthConnect].
	asyncCtx := teltrace.DetachContextForAsync(ctx)
	jobCtx, jobCancel := context.WithCancel(asyncCtx)
	job := &oauthConnectJob{
		phase:  OAuthPhaseRunning,
		cancel: jobCancel,
		done:   make(chan struct{}),
	}
	if _, loaded := gw.oauthConnectJobs.LoadOrStore(idStr, job); loaded {
		jobCancel()
		return ErrOAuthConnectBusy
	}

	// Evict the cached client.
	if cli := gw.cache.Get(integrationID); cli != nil {
		cli.CloseSession()
	}
	gw.cache.Delete(integrationID)

	// Run the OAuth connect job in a background goroutine.
	go runIntegrationOAuthConnect(jobCtx, gw, integrationID, job)

	return nil
}

// CancelIntegrationOAuthConnect aborts an in-flight OAuth connect job (running or
// awaiting_browser). It returns whether a job was canceled. There is no active job
// if it returns false (idle, already finished, or unknown integration from the caller’s view).
func CancelIntegrationOAuthConnect(integrationID ulid.ULID) (cancelled bool) {
	gw, ok := SnapshotGateway()
	if !ok {
		return false
	}
	idStr := integrationID.String()
	v, ok := gw.oauthConnectJobs.Load(idStr)
	if !ok {
		return false
	}
	j := v.(*oauthConnectJob)
	j.mu.Lock()
	ph := j.phase
	if ph != OAuthPhaseRunning && ph != OAuthPhaseAwaitingBrowser {
		j.mu.Unlock()
		return false
	}
	// Mark failed before canceling so [BeginIntegrationOAuthConnect] can immediately
	// replace this job without racing the background goroutine’s phase update.
	j.phase = OAuthPhaseFailed
	j.errMsg = "Sign-in was canceled."
	c := j.cancel
	done := j.done
	j.mu.Unlock()
	if c != nil {
		c()
	}
	if done != nil {
		timer := time.NewTimer(oauthCancelWaitTimeout)
		defer timer.Stop()
		select {
		case <-done:
		case <-timer.C:
		}
	}
	return true
}

// IntegrationOAuthConnectStatus reports progress for [BeginIntegrationOAuthConnect].
func IntegrationOAuthConnectStatus(ctx context.Context, integrationID ulid.ULID) (st OAuthConnectStatus) {
	_, span, spanEnd := teltrace.StartSpan(ctx, tracer, "mcp.integration.oauth_connect.status",
		trace.WithAttributes(attrs.ULID(resource.Integration, integrationID)))
	defer func() {
		if span.IsRecording() {
			span.SetAttributes(attrs.String("mcp.oauth_connect.status.phase", st.Phase))
		}
		spanEnd("integration oauth connect job status retrieved", nil)
	}()

	gw, snapOK := SnapshotGateway()
	if !snapOK {
		st = OAuthConnectStatus{Phase: OAuthPhaseFailed, Error: "MCP gateway is not available."}
		return st
	}

	v, ok := gw.oauthConnectJobs.Load(integrationID.String())
	if !ok {
		st = OAuthConnectStatus{Phase: OAuthPhaseIdle}
		return st
	}

	j := v.(*oauthConnectJob)
	j.mu.Lock()
	defer j.mu.Unlock()
	switch j.phase {
	case OAuthPhaseRunning:
		// Phase 1: submitting the OAuth request to the IdP.
		st = OAuthConnectStatus{Phase: OAuthPhaseRunning}
	case OAuthPhaseAwaitingBrowser:
		// Phase 2: the IdP wants us to redirect the user to the callback URL.
		st = OAuthConnectStatus{Phase: OAuthPhaseAwaitingBrowser, AuthorizationURL: j.authURL}
	case OAuthPhaseSucceeded:
		// Phase 3: the user completed the OAuth flow and the tokens were exchanged.
		st = OAuthConnectStatus{Phase: OAuthPhaseSucceeded}
	case OAuthPhaseFailed:
		// Phase 4: the OAuth flow failed.
		st = OAuthConnectStatus{Phase: OAuthPhaseFailed, Error: j.errMsg}
	default:
		st = OAuthConnectStatus{Phase: OAuthPhaseIdle}
	}
	return st
}

// CompleteOAuthRedirect delivers the browser callback to the in-memory waiter for OAuth state.
// On success returns (integration ID, true, nil). Unknown or expired state returns (zero, false, error).
// IdP denial, missing code, or state mismatch notify the blocked fetcher and return (zero, false, nil).
func CompleteOAuthRedirect(state, code, stateQuery, oauthErr string) (id ulid.ULID, success bool, err error) {
	gw, ok := SnapshotGateway()
	if !ok {
		return ulid.ULID{}, false, ErrMCPShutdown
	}
	gw.oauthWait.DropExpired()
	return gw.oauthWait.Complete(state, code, stateQuery, oauthErr)
}

// -----------------------------------------------------------------------------
// OAuth integration — internal (job state and helpers)
// -----------------------------------------------------------------------------

// oauthConnectJob is a job to connect an integration via OAuth interactively
// using the browser and a background goroutine.
type oauthConnectJob struct {
	mu      sync.Mutex
	phase   string
	authURL string
	errMsg  string
	cancel  context.CancelFunc // parent of the connect context; ends an in-flight interactive wait
	done    chan struct{}      // closed when runIntegrationOAuthConnect returns
}

// oauthConnectInProgress checks if there is a running or awaiting browser OAuth
// connect job for a given integration.
func oauthConnectInProgress(gw *Gateway, integrationID ulid.ULID) bool {
	if gw == nil {
		return false
	}
	v, ok := gw.oauthConnectJobs.Load(integrationID.String())
	if !ok {
		return false
	}
	j := v.(*oauthConnectJob)
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.phase == OAuthPhaseRunning || j.phase == OAuthPhaseAwaitingBrowser
}

// publishOAuthAuthURL publishes the OAuth authorization URL for a given integration.
func publishOAuthAuthURL(gw *Gateway, integrationID ulid.ULID, authURL string) {
	if gw == nil {
		return
	}
	v, ok := gw.oauthConnectJobs.Load(integrationID.String())
	if !ok {
		return
	}
	j := v.(*oauthConnectJob)
	j.mu.Lock()
	defer j.mu.Unlock()
	j.authURL = authURL
	if j.phase == OAuthPhaseRunning {
		j.phase = OAuthPhaseAwaitingBrowser
	}
}

// runIntegrationOAuthConnect runs the OAuth connect job as a background goroutine.
func runIntegrationOAuthConnect(parentCtx context.Context, gw *Gateway, integrationID ulid.ULID, job *oauthConnectJob) {
	if job != nil && job.done != nil {
		defer close(job.done)
	}
	defer scheduleOAuthJobRemoval(gw, integrationID.String(), job, 2*time.Minute)
	if job.cancel != nil {
		defer job.cancel()
	}

	ctxRun, _, spanEnd := teltrace.StartSpan(parentCtx, tracer, "mcp.integration.oauth_connect.run",
		trace.WithAttributes(attrs.ULID(resource.Integration, integrationID)))
	var err error
	defer func() { spanEnd("integration oauth connect run finished", err) }()

	ctxCache, _, endCache := teltrace.StartSpan(ctxRun, tracer, "mcp.integration.oauth_connect.cache_get_or_create",
		trace.WithAttributes(attrs.ULID(resource.Integration, integrationID)))
	oauthCtx := oauthclient.WithInteractive(ctxCache)
	oauthCtx, cancel := context.WithTimeout(oauthCtx, 25*time.Minute)
	defer cancel()

	_, err = getOrCreateIntegrationClient(oauthCtx, integrationID) // interactive OAuth may block in NewClient
	endCache("oauth connect cache get or create finished", err)

	// Persist [enum.IntegrationStatusRegRequired] when [oauthclient.ErrRegistrationRequired]
	// occurs while the OAuth connect job is still running, otherwise skip persisting.
	if err != nil {
		allowOAuthUpdate := errors.Is(err, oauthclient.ErrRegistrationRequired)
		if _, _, perr := persistErrStatus(ctxRun, integrationID, err, allowOAuthUpdate); perr != nil {
			rlog.ErrorAttrs(ctxRun, "mcp oauth: could not persist integration status after connect failure",
				slog.Any("err", perr),
				slog.String("integration_id", integrationID.String()),
			)
		}
	}

	// Update job state based on the result of the OAuth connect attempt.
	job.mu.Lock()
	defer job.mu.Unlock()
	if err != nil {
		job.phase = OAuthPhaseFailed
		job.errMsg = publicOAuthConnectFailure(err)
		rlog.ErrorAttrs(context.Background(), "mcp oauth background connect failed",
			slog.Any("err", err),
			slog.String("integration_id", integrationID.String()),
		)
		return
	}
	job.phase = OAuthPhaseSucceeded
}

// publicOAuthConnectFailure maps errors to a short, client-safe message for [OAuthConnectStatus.Error].
// Full errors are logged in [runIntegrationOAuthConnect].
func publicOAuthConnectFailure(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, ErrMCPShutdown):
		return "MCP gateway is not available."
	case errors.Is(err, oauthclient.ErrOAuthInteractiveRequired):
		return "Browser authorization is required."
	case errors.Is(err, oauthclient.ErrRegistrationRequired):
		return "OAuth client registration is required."
	case errors.Is(err, oauthclient.ErrOAuthUnknownOrExpiredState),
		errors.Is(err, oauthclient.ErrOAuthAuthorizationFromIdP),
		errors.Is(err, oauthclient.ErrOAuthMissingCode),
		errors.Is(err, oauthclient.ErrOAuthStateMismatch),
		errors.Is(err, oauthclient.ErrOAuthAuthorizationTimedOut),
		errors.Is(err, oauthclient.ErrOAuthAuthorizeURLMissingState):
		return "OAuth authorization did not complete."
	case errors.Is(err, oauthclient.ErrOAuthTokenExchange):
		return "OAuth token exchange failed."
	case errors.Is(err, oauthclient.ErrNoAuthorizationServers),
		errors.Is(err, oauthclient.ErrResolveOAuthContext),
		errors.Is(err, oauthclient.ErrAuthServerMetadataMissingIssuer):
		return "OAuth configuration could not be resolved."
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return "Connection timed out or was canceled."
	default:
		return "MCP connection failed."
	}
}

// scheduleOAuthJobRemoval schedules the removal of an OAuth connect job after a given duration.
func scheduleOAuthJobRemoval(gw *Gateway, idStr string, job *oauthConnectJob, after time.Duration) {
	time.AfterFunc(after, func() {
		if gw != nil {
			gw.oauthConnectJobs.CompareAndDelete(idStr, job)
		}
	})
}
