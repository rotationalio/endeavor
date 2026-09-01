package server

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/gimlet"
	gimletcsrf "go.rtnl.ai/gimlet/csrf"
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
	names := gimletcsrf.Namespace{
		Cookie:          gimletcsrf.Cookie,
		ReferenceCookie: gimletcsrf.ReferenceCookie,
	}
	if namespacer, ok := s.csrf.(gimletcsrf.Namespacer); ok {
		names = namespacer.Namespace()
	}

	_, cookieErr := c.Cookie(names.Cookie)
	_, referenceErr := c.Cookie(names.ReferenceCookie)
	if cookieErr == nil && referenceErr == nil {
		return nil
	}
	return s.csrf.SetDoubleCookieToken(c)
}
