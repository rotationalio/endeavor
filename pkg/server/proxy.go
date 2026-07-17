package server

import (
	"context"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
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

		// Rewrite 'v2' paths to 'v1' paths; Quarterdeck expects 'v1' paths.
		r.Out.URL.Path = strings.Replace(r.Out.URL.Path, "v2/", "v1/", 1)
	}
}
