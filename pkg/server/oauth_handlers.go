package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/oauth/client/callbacks"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/rlog"
)

// errOAuthCallbackHTTP signals the outer span should record failure when the handler wrote a 4xx/5xx.
var errOAuthCallbackHTTP = errors.New("oauth callback returned error status")

// MCPIntegrationOAuthCallback handles the browser redirect from the IdP for MCP integration OAuth.
func (s *Server) MCPIntegrationOAuthCallback(c *gin.Context) {
	ctx, _, spanEnd := newSpan(c, "oauth.callback.mcp")
	c.Request = c.Request.WithContext(ctx)
	defer func() {
		var endErr error
		if st := c.Writer.Status(); st >= http.StatusBadRequest {
			endErr = errOAuthCallbackHTTP
		}
		spanEnd("mcp oauth callback handled", endErr)
	}()

	if !mcp.GatewayAvailable() {
		c.String(http.StatusInternalServerError, "MCP gateway is not available")
		return
	}

	h := callbacks.RedirectHandler(callbacks.RedirectHandlerOptions{
		// Deliver completes the OAuth flow interactively and returns the integration ID if successful.
		Deliver: func(c *gin.Context, state, code, stateQuery, oauthErr string) (callbacks.ContextKey, bool, error) {
			integrationID, ok, err := mcp.CompleteOAuthRedirect(state, code, stateQuery, oauthErr)
			return callbacks.ContextKey(integrationID.String()), ok, err
		},
		// QueueSideEffects queues an integration refresh when the OAuth flow is successful.
		QueueSideEffects: func(c *gin.Context, contextKey callbacks.ContextKey) {
			id, perr := ulid.Parse(string(contextKey))
			if perr != nil {
				rlog.WarnAttrs(c.Request.Context(), "oauth callback: parse integration id failed",
					slog.Any("err", perr), slog.String("integration_id", string(contextKey)))
				return
			}

			if qerr := s.tasks.Queue(
				&mcp.IntegrationRefreshTask{Store: s.store, IntegrationID: id},
				radish.WithContext(teltrace.DetachContextForAsync(c.Request.Context())),
				radish.WithRetries(3),
				radish.WithBackOff(backoff.NewExponentialBackOff()),
			); qerr != nil {
				rlog.WarnAttrs(c.Request.Context(), "could not queue integration refresh after oauth callback",
					slog.Any("err", qerr),
					slog.String("integration_id", string(contextKey)),
				)
				teltrace.AddSpanEvent(c.Request.Context(), "oauth.callback.queue_refresh_failed",
					teltrace.UlidAttrs("integration.id", id)...,
				)
			}
		},
		// RedirectURL redirects the user to the integration detail page with a
		// query flag that indicates the OAuth flow completed.
		RedirectURL: func(contextKey callbacks.ContextKey) string {
			return "/tools/" + string(contextKey) + "?oauth=complete"
		},
	})
	h(c)
}
