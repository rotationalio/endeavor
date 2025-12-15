package server

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
)

var (
	quarterdeckProxySetup sync.Once
	quarterdeckProxy      gin.HandlerFunc
)

// QuarterdeckProxy returns a Gin handler that proxies requests to the Quarterdeck
// service, rewriting the request as needed. This handler is used to forward requests
// to Quarterdeck for authentication and user management.
//
// TODO: handle request tracing by adding the request ID to the headers (which needs
// updated functionality in Gimlet to get the requestID from the headers of the request)
func (s *Server) QuarterdeckProxy() gin.HandlerFunc {
	quarterdeckProxySetup.Do(func() {
		proxyURL := s.conf.Auth.ProxyURL()
		if proxyURL == nil {
			quarterdeckProxy = func(c *gin.Context) {
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, api.Error("quarterdeck reverse proxy is not available"))
			}
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(proxyURL)

		// Rewrite request headers with a custom director.
		director := proxy.Director
		proxy.Director = func(req *http.Request) {
			director(req)

			// Keep the host URL
			req.Header.Set("X-Forwarded-Host", req.Host)

			// Set the host to the proxy URL host.
			req.Host = proxyURL.Host

			// Set the origin to the proxy URL. This is required for CSRF protection.
			origin := &url.URL{
				Scheme: proxyURL.Scheme,
				Host:   proxyURL.Host,
			}
			req.Header.Set("Origin", origin.String())
		}

		quarterdeckProxy = gin.WrapH(proxy)
	})
	return quarterdeckProxy
}
