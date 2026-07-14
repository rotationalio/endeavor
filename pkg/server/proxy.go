package server

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"

	"github.com/gin-gonic/gin"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
)

// quarterdeckProxyRewrite returns a function that rewrites the request to the Quarterdeck origin,
// sets the Origin header for CSRF protection, and preserves the X-Forwarded-* headers.
func quarterdeckProxyRewrite(proxyURL *url.URL) func(*httputil.ProxyRequest) {
	return func(r *httputil.ProxyRequest) {
		// Set the URL to the proxy URL like httputil.NewSingleHostReverseProxy does.
		r.SetURL(proxyURL)

		// Save any X-Forwarded-For headers from the client and append
		// to them for the upstream.
		r.Out.Header["X-Forwarded-For"] = r.In.Header["X-Forwarded-For"]
		r.SetXForwarded()

		// Set the origin to the proxy URL. This is required for CSRF protection.
		origin := &url.URL{
			Scheme: proxyURL.Scheme,
			Host:   proxyURL.Host,
		}
		r.Out.Header.Set("Origin", origin.String())
	}
}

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
				c.AbortWithStatusJSON(http.StatusServiceUnavailable, api.Reply{Success: false, Error: "quarterdeck reverse proxy is not available"})
			}
			return
		}

		proxy := &httputil.ReverseProxy{
			Rewrite: quarterdeckProxyRewrite(proxyURL),
		}

		quarterdeckProxy = gin.WrapH(proxy)
	})
	return quarterdeckProxy
}
