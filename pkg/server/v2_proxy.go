package server

import (
	"context"
	"net/http"
	"net/http/httputil"
	"sync"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
)

var (
	quarterdeckProxyHandlerSetup sync.Once
	quarterdeckProxyHandler      HandlerFunc
)

// QuarterdeckProxyHandler returns a HandlerFunc that proxies requests to the Quarterdeck
func (s *Server) QuarterdeckProxyHandler() HandlerFunc {
	quarterdeckProxyHandlerSetup.Do(func() {
		proxyURL := s.conf.Auth.ProxyURL()
		if proxyURL == nil {
			quarterdeckProxyHandler = func(ctx context.Context, c *gin.Context) *errors.HTTPError {
				return api.Error(http.StatusServiceUnavailable, errors.New("quarterdeck reverse proxy is not available"), "quarterdeck reverse proxy is not available")
			}
			return
		}

		proxy := &httputil.ReverseProxy{
			Rewrite: quarterdeckProxyRewrite(proxyURL),
		}

		quarterdeckProxyHandler = func(ctx context.Context, c *gin.Context) *errors.HTTPError {
			proxy.ServeHTTP(c.Writer, c.Request)
			return nil
		}
	})
	return quarterdeckProxyHandler
}
