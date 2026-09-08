package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	experimentroutes "go.rtnl.ai/endeavor/dev/experiments/routes"
)

type Route = experimentroutes.Route

// DynamicRouteEngine keeps one Gin catch-all route and matches the current list.
type DynamicRouteEngine struct {
	mu     sync.RWMutex
	routes []Route
	router *gin.Engine
}

func NewDynamicRouteEngine(routes []Route) *DynamicRouteEngine {
	engine := &DynamicRouteEngine{router: gin.New()}
	engine.router.Any("/*route", engine.handle)
	engine.Reload(routes)
	return engine
}

func (e *DynamicRouteEngine) Reload(routes []Route) {
	e.mu.Lock()
	e.routes = routes
	e.mu.Unlock()
}

func (e *DynamicRouteEngine) handle(c *gin.Context) {
	if c.Request.Method == http.MethodPost && c.Request.URL.Path == experimentroutes.ReloadPath {
		e.ReloadHandler(c)
		return
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, route := range e.routes {
		if route.Method == c.Request.Method && route.Path == c.Request.URL.Path {
			c.String(http.StatusOK, route.Message)
			return
		}
	}

	c.Status(http.StatusNotFound)
}

// ReloadHandler replaces routes from a JSON array in the request body.
func (e *DynamicRouteEngine) ReloadHandler(c *gin.Context) {
	var routes []Route
	_ = c.ShouldBindJSON(&routes)
	e.Reload(routes)
	c.Status(http.StatusNoContent)
}

func (e *DynamicRouteEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.router.ServeHTTP(w, r)
}
