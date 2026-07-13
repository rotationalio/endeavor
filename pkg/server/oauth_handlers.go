package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/mcp"
	oauthclient "go.rtnl.ai/endeavor/pkg/oauth/client"
	"go.rtnl.ai/endeavor/pkg/oauth/client/callbacks"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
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

	if _, ok := mcp.SnapshotGateway(); !ok {
		c.String(http.StatusInternalServerError, "MCP gateway is not available")
		return
	}

	// TODO: if this is used for other OAuth flows, we should consider building
	// this once on server startup and reusing it.
	h := callbacks.RedirectHandler(callbacks.RedirectHandlerOptions{
		// Deliver completes the OAuth flow interactively and returns the integration ID if successful.
		// NOTE: this is traced extensively for troubleshooting auth issues.
		Deliver: func(c *gin.Context, state, code, stateQuery, oauthErr string) (callbacks.ContextKey, bool, error) {
			reqCtx := c.Request.Context()
			teltrace.AddSpanEvent(reqCtx, "oauth.callback.request_shape",
				attrs.Int("oauth.state.len", len(state)),
				attribute.Bool("oauth.code.present", code != ""),
				attribute.Bool("oauth.error_param.present", oauthErr != ""),
				attrs.String("http.request.host", c.Request.Host),
			)
			integrationID, ok, err := mcp.CompleteOAuthRedirect(state, code, stateQuery, oauthErr)
			if err != nil {
				ev := []attribute.KeyValue{
					attribute.Bool("oauth.callback.success", false),
					attribute.Bool("oauth.callback.delivery_error", true),
				}
				if errors.Is(err, oauthclient.ErrOAuthUnknownOrExpiredState) {
					ev = append(ev, attrs.String("oauth.callback.error_class", "unknown_state"))
				} else {
					ev = append(ev, attrs.String("oauth.callback.error_class", "other"))
				}
				teltrace.AddSpanEvent(reqCtx, "oauth.callback.complete", ev...)
				return callbacks.ContextKey(integrationID.String()), ok, err
			}
			teltrace.AddSpanEvent(reqCtx, "oauth.callback.complete",
				attribute.Bool("oauth.callback.success", ok),
				attribute.Bool("oauth.callback.delivery_error", false),
			)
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
				&mcp.IntegrationRefreshTask{Store: s.storev2, IntegrationID: id},
				radish.WithContext(teltrace.DetachContextForAsync(c.Request.Context())),
				radish.WithRetries(1),
				radish.WithBackOff(backoff.NewExponentialBackOff()),
			); qerr != nil {
				rlog.WarnAttrs(c.Request.Context(), "could not queue integration refresh after oauth callback",
					slog.Any("err", qerr),
					slog.String("integration_id", string(contextKey)),
				)
				teltrace.AddSpanEvent(c.Request.Context(), "oauth.callback.queue_refresh_failed",
					attrs.ULID(resource.Integration, id),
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
