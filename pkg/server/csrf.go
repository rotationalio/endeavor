package server

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
)

// csrfProtection applies Fetch Metadata policy globally and checks verified bearer credentials only through Gimlet's metadata fallback.
func csrfProtection(conf config.CSRFConfig, issuer auth.Authenticator) gin.HandlerFunc {
	// Add a verified bearer token fallback.
	opts := append(conf.Options(), csrf.WithFallback(func(c *gin.Context) bool {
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
