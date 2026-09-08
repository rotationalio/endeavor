package main

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	experimentroutes "go.rtnl.ai/endeavor/dev/experiments/routes"
)

type Route = experimentroutes.Route

// DynamicEngine supports replacing the Gin route table while serving requests.
type DynamicEngine struct {
	mu     sync.RWMutex
	router *gin.Engine
}

func NewDynamicEngine(routes []Route) *DynamicEngine {
	engine := &DynamicEngine{}
	engine.Reload(routes)
	return engine
}

// Reload builds a new Gin engine and swaps it in after all routes are registered.
func (e *DynamicEngine) Reload(routes []Route) {
	router := gin.New()
	router.POST(experimentroutes.ReloadPath, e.ReloadHandler)
	for _, route := range routes {
		message := route.Message
		router.Handle(route.Method, route.Path, func(c *gin.Context) {
			c.String(http.StatusOK, message)
		})
	}

	e.mu.Lock()
	e.router = router
	e.mu.Unlock()
}

// ServeHTTP serves from the current immutable Gin engine.
func (e *DynamicEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.mu.RLock()
	router := e.router
	e.mu.RUnlock()
	router.ServeHTTP(w, r)
}

// ReloadHandler replaces routes from a JSON array in the request body.
func (e *DynamicEngine) ReloadHandler(c *gin.Context) {
	var routes []Route
	_ = c.ShouldBindJSON(&routes)
	e.Reload(routes)
	c.Status(http.StatusNoContent)
}
