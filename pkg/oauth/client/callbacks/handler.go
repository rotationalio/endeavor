// Package callbacks provides [github.com/gin-gonic/gin] [gin.HandlerFunc] constructors for the
// OAuth 2.0 authorization redirect (browser callback). Protocol parsing stays here; application
// policy (redirect targets, side effects) is supplied via [RedirectHandlerOptions].
package callbacks

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/oauth/client/callbacks")

// PublicDeliverErrorBody is the fixed plain-text response when [RedirectHandlerOptions.Deliver] returns an error
// (avoids reflecting raw IdP or internal error strings to the browser).
const PublicDeliverErrorBody = "OAuth callback could not be processed. Return to the app and try again."

// ContextKey is an opaque application-defined string.
type ContextKey string

// RedirectHandlerOptions configures [RedirectHandler].
type RedirectHandlerOptions struct {
	// Deliver reads OAuth query parameters from the redirect.
	//  * Return success=false with err=nil when the in-process waiter was notified
	// 	  notified of failure (IdP error, missing code, etc.).
	//  * Return success=true and a non-empty contextKey when the browser should
	// 	  be redirected (QueueSideEffects and RedirectURL run).
	//  * Return err to respond with HTTP 400.
	Deliver func(c *gin.Context, state, code, stateQuery, oauthErr string) (contextKey ContextKey, success bool, err error)

	// QueueSideEffects runs after successful Deliver, before RedirectURL.
	// Errors should be logged by the implementation. This function is optional.
	QueueSideEffects func(c *gin.Context, contextKey ContextKey)

	// RedirectURL is the post-success Location; contextKey is an opaque
	// application-defined string.
	RedirectURL func(contextKey ContextKey) string

	// IncompleteMessage is the plain-text body when Deliver returns
	// success=false and err=nil.
	IncompleteMessage string
}

// RedirectHandler returns a Gin handler for the OAuth authorization redirect URI.
func RedirectHandler(opts RedirectHandlerOptions) gin.HandlerFunc {
	if opts.IncompleteMessage == "" {
		opts.IncompleteMessage = "OAuth authorization did not complete. Close this window and try again from the page where you started."
	}
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		ctx, _, spanEnd := teltrace.StartSpan(ctx, tracer, "oauth.callbacks.redirect")
		c.Request = c.Request.WithContext(ctx)
		var err error
		defer func() { spanEnd("oauth redirect handled", err) }()

		// Query parameters for oauth callback (RFC 6749)
		state := c.Query("state")
		code := c.Query("code")
		oauthErr := c.Query("error")

		// Deliver
		var contextKey ContextKey
		var success bool
		if opts.Deliver == nil {
			err = ErrOAuthMisconfiguration
			c.String(http.StatusInternalServerError, "OAuth misconfiguration: deliver function is nil")
			return
		}
		contextKey, success, err = opts.Deliver(c, state, code, state, oauthErr)

		// Deliver error
		if err != nil {
			teltrace.AddSpanEvent(ctx, "oauth.callback.deliver_error", attrs.String("error", err.Error()))
			rlog.WarnAttrs(ctx, "oauth redirect deliver failed", slog.Any("err", err))
			c.String(http.StatusBadRequest, "%s", PublicDeliverErrorBody)
			return
		}

		// Incomplete authorization
		if !success {
			c.String(http.StatusOK, "%s", opts.IncompleteMessage)
			return
		}

		// Empty context key
		if contextKey == "" {
			teltrace.AddSpanEvent(ctx, "oauth.callback.empty_context_key")
			err = ErrOAuthMisconfiguration
			c.String(http.StatusInternalServerError, "OAuth misconfiguration: empty context key")
			return
		}

		// QueueSideEffects
		if opts.QueueSideEffects != nil {
			opts.QueueSideEffects(c, contextKey)
		}

		// Redirect
		loc := ""
		if opts.RedirectURL != nil {
			loc = opts.RedirectURL(contextKey)
		}

		if loc == "" {
			teltrace.AddSpanEvent(ctx, "oauth.callback.empty_redirect")
			err = ErrOAuthMisconfiguration
			c.String(http.StatusInternalServerError, "OAuth misconfiguration: empty redirect")
			return
		}

		c.Redirect(http.StatusSeeOther, loc)
	}
}
