package server

import (
	"net/http/httputil"
	"sync"

	"github.com/gin-gonic/gin"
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
		proxy := httputil.NewSingleHostReverseProxy(s.conf.Auth.ProxyURL())
		quarterdeckProxy = gin.WrapH(proxy)
	})
	return quarterdeckProxy
}
