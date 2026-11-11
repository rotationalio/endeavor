package server

import (
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
)

// Apply Fetch Metadata policy globally, allowing API credentials through the
// missing-metadata fallback. Route authentication still validates every request.
func csrfProtection(conf config.CSRFConfig, issuer auth.Authenticator) gin.HandlerFunc {
	opts := append(conf.Options(), csrf.WithFallback(func(c *gin.Context) bool {
		// Adds verified Bearer token fallback.
		if issuer == nil {
			return false
		}
		token, source, err := auth.GetAccessTokenAndSource(c)
		if err != nil || source != auth.AuthenticationSourceBearer {
			return false
		}
		claims, err := issuer.Verify(token)
		if err != nil || claims == nil {
			return false
		}

		traceCSRFEvent(c, "csrf.request.accepted_by_fallback")
		return true
	}))

	// The middleware checks and adds a trace event for rejections.
	middleware := csrf.Middleware(opts...)
	return func(c *gin.Context) {
		// MCP API-key requests use an explicit Basic header, which route auth
		// validates after CSRF. Keep this exception scoped to MCP routes.
		route := c.FullPath()
		if route == "/mcp" || strings.HasPrefix(route, "/mcp/") {
			if _, _, ok := c.Request.BasicAuth(); ok {
				traceCSRFEvent(c, "csrf.request.accepted_by_fallback")
				c.Next()
				return
			}
		}

		middleware(c)
		if c.Writer.Header().Get(conf.ErrorHeader()) == csrf.ErrorRequestRejected {
			traceCSRFEvent(c, "csrf.request.rejected")
		}
	}
}

// traceCSRFEvent records a CSRF decision on the active request span when tracing is enabled.
func traceCSRFEvent(c *gin.Context, name string) {
	span := trace.SpanFromContext(c.Request.Context())
	if !span.IsRecording() {
		return
	}

	attrs := []attribute.KeyValue{
		attribute.String("http.request.method", c.Request.Method),
	}
	if route := c.FullPath(); route != "" {
		attrs = append(attrs, attribute.String("http.route", route))
	}
	span.AddEvent(name, trace.WithAttributes(attrs...))
}
