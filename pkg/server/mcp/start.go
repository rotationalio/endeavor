package mcp

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

var startMu sync.Mutex

// Mounts registered transport and configuration routes; run after router
// middleware is installed.
func Start(router *gin.Engine, authHandler gin.HandlerFunc) error {
	if router == nil || authHandler == nil {
		return ErrRouterAndAuthRequired
	}

	startMu.Lock()
	defer startMu.Unlock()

	packageState.Lock()
	defer packageState.Unlock()

	if packageState.options == nil {
		return ErrInitRequired
	}
	if packageState.router != nil {
		if packageState.router == router {
			return nil
		}
		return ErrRoutesAlreadyStarted
	}

	mcpGroup := router.Group("/mcp", authHandler)
	// TODO: PATCH config handler disabled until runtime configuration persistence is researched and planned
	// mcpGroup.PATCH("/config", patchConfigHandler)
	for _, server := range packageState.servers {
		mcpGroup.Any(server.route, gin.WrapH(httpHandler(server)))
	}
	packageState.router = router
	return nil
}

// Gates transport requests on current server policy before invoking the SDK handler.
func httpHandler(server *Server) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !runtimeEnabled() {
			http.NotFound(w, r)
			return
		}
		server.handler.ServeHTTP(w, r)
	})
}
