package server

import (
	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth"
	csrf "go.rtnl.ai/gimlet/csrf/secfetch"
)

// csrfProtection applies Fetch Metadata policy globally and checks verified bearer credentials only through Gimlet's metadata fallback.
func csrfProtection(conf config.CSRFConfig, issuer auth.Authenticator) gin.HandlerFunc {
	opts := append(conf.Options(), csrf.WithFallback(func(c *gin.Context) bool {
		if issuer == nil {
			return false
		}
		token, source, err := auth.GetAccessTokenAndSource(c)
		if err != nil || source != auth.AuthenticationSourceBearer {
			return false
		}
		claims, err := issuer.Verify(token)
		return err == nil && claims != nil
	}))
	return csrf.Middleware(opts...)
}
