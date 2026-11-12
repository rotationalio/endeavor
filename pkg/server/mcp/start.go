package mcp

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	httpc "go.rtnl.ai/endeavor/pkg/http"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
)

var startMu sync.Mutex

// Start mounts registered MCP routes after router authentication is ready.
func Start(router *gin.Engine, auth *quarterdeck.Quarterdeck, authHandler gin.HandlerFunc) error {
	if router == nil || auth == nil || authHandler == nil {
		return ErrRouterAndAuthRequired
	}

	cfg := getSettings()
	if cfg == nil {
		return ErrInitRequired
	}

	startMu.Lock()
	defer startMu.Unlock()

	packageState.Lock()
	defer packageState.Unlock()

	if packageState.router != nil {
		if packageState.router == router {
			return nil
		}
		return ErrRoutesAlreadyStarted
	}

	if !cfg.enabled {
		packageState.router = router
		return nil
	}

	authMiddleware, err := AcceptBasicAPIKeyMiddleware(auth)
	if err != nil {
		return err
	}

	mcpGroup := router.Group("/mcp", authMiddleware, authHandler, claimsContextMiddleware)
	for _, server := range packageState.servers {
		mcpGroup.Any(server.route, gin.WrapH(httpHandler(server)))
	}
	packageState.router = router
	return nil
}

// Shutdown clears the registered MCP servers so the package can be initialized
// again.
func Shutdown() {
	startMu.Lock()
	defer startMu.Unlock()

	packageState.Lock()
	packageState.settings = nil
	packageState.servers = nil
	packageState.router = nil
	packageState.Unlock()
}

// Gates transport requests on current server policy before invoking the SDK handler.
func httpHandler(server *Server) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if server.config == nil || !server.config.enabled {
			http.NotFound(w, r)
			return
		}
		server.handler.ServeHTTP(w, r)
	})
}

// Copies authenticated request values into the standard HTTP request context
// before the SDK handler invokes tools.
func claimsContextMiddleware(c *gin.Context) {
	// Set claims
	claims, err := auth.GetClaims(c)
	if err != nil || claims == nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	gimlet.SetContext(c, gimlet.KeyUserClaims, claims)

	// Set the access token
	if token, ok := gimlet.Get(c, gimlet.KeyAccessToken); ok {
		if accessToken, ok := token.(string); ok && accessToken != "" {
			gimlet.SetContext(c, gimlet.KeyAccessToken, accessToken)
			ctx := httpc.ContextWithBearer(c.Request.Context(), accessToken)
			c.Request = c.Request.WithContext(ctx)
		}
	}
	c.Next()
}
