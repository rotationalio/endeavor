package server

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/csrf"
)

// Returns true if the origin is a local HTTP URL.
func isLocalHTTPOrigin(origin string) bool {
	parsed, err := url.Parse(origin)
	return err == nil && parsed.Scheme == "http" && gimlet.IsLocalhost(parsed.Hostname())
}

// Returns middleware that lazily issues both CSRF cookies on safe requests after
// authentication.
// Existing cookies are left untouched so another browser tab cannot invalidate
// a token already rendered into a page.
func (s *Server) csrfBootstrap() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.csrf == nil || (c.Request.Method != http.MethodGet &&
			c.Request.Method != http.MethodHead &&
			c.Request.Method != http.MethodOptions) {
			c.Next()
			return
		}

		if err := s.ensureCSRFToken(c); err != nil {
			c.Error(err)
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		c.Next()
	}
}

// Wraps Gimlet's CSRF middleware to add tracing for rejected requests.
func csrfProtection(verifier csrf.TokenVerifier) gin.HandlerFunc {
	protection := csrf.DoubleCookie(verifier)

	return func(c *gin.Context) {
		if source, err := auth.GetAuthenticationSource(c); err == nil &&
			source == auth.AuthenticationSourceBearer {
			// Skip CSRF only when Gimlet confirms that this request was
			// authenticated by a bearer token. This is different from merely
			// checking whether an Authorization header is present: Gimlet marks
			// a request refreshed through cookies as cookie-authenticated, so it
			// remains protected below.
			//
			// For CSRF purposes, a cross-origin browser cannot normally add the
			// Authorization header without a permitted CORS preflight. Since
			// the browser does not attach the bearer credential automatically,
			// this request is not exposed to classic cookie-based CSRF.
			//
			// References:
			// - OWASP CSRF Prevention, "Disallowing Simple Requests":
			// https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#disallowing-simple-requests
			// - MDN CORS, "Preflight request":
			// https://developer.mozilla.org/en-US/docs/Glossary/Preflight_request
			// - OWASP OAuth 2.0, "Terminology -> Access Tokens":
			// https://cheatsheetseries.owasp.org/cheatsheets/OAuth2_Cheat_Sheet.html#terminology
			c.Next()
			return
		}

		if c.GetHeader("X-Endeavor-CSRF-Retry") == "true" {
			trace.SpanFromContext(c.Request.Context()).AddEvent("csrf.frontend_retry")
		}

		protection(c)

		if c.IsAborted() && c.Writer.Status() == http.StatusForbidden {
			reason := "invalid_token"
			trace.SpanFromContext(c.Request.Context()).AddEvent(
				"csrf.validation_failed",
				trace.WithAttributes(attribute.String("csrf.failure_reason", reason)),
			)
		}
	}
}

// Explicitly bootstraps a CSRF token for API clients.
func (s *Server) CSRFToken(c *gin.Context) {
	if err := s.ensureCSRFToken(c); err != nil {
		c.Error(err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}

// Ensures CSRF cookies are set on the response.
func (s *Server) ensureCSRFToken(c *gin.Context) error {
	names := csrf.Namespace{
		Cookie:          csrf.Cookie,
		ReferenceCookie: csrf.ReferenceCookie,
	}
	if namespacer, ok := s.csrf.(csrf.Namespacer); ok {
		names = namespacer.Namespace()
	}

	_, cookieErr := c.Cookie(names.Cookie)
	_, referenceErr := c.Cookie(names.ReferenceCookie)
	if cookieErr == nil && referenceErr == nil {
		return nil
	}
	return s.csrf.SetDoubleCookieToken(c)
}
