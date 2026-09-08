package main

import (
	"encoding/json"
	"net/http"
	"sync/atomic"

	experimentroutes "go.rtnl.ai/endeavor/dev/experiments/routes"
)

type Route = experimentroutes.Route

// DynamicMuxEngine atomically swaps complete standard-library ServeMux values.
type DynamicMuxEngine struct {
	router atomic.Pointer[http.ServeMux]
}

func NewDynamicMuxEngine(routes []Route) *DynamicMuxEngine {
	engine := &DynamicMuxEngine{}
	engine.Reload(routes)
	return engine
}

// Reload builds a new Go 1.22+ ServeMux and publishes it atomically.
func (e *DynamicMuxEngine) Reload(routes []Route) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+experimentroutes.ReloadPath, e.ReloadHandler)
	for _, route := range routes {
		message := route.Message
		mux.HandleFunc(route.Method+" "+route.Path, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(message))
		})
	}
	e.router.Store(mux)
}

// ReloadHandler replaces routes from a JSON array in the request body.
func (e *DynamicMuxEngine) ReloadHandler(w http.ResponseWriter, r *http.Request) {
	var routes []Route
	_ = json.NewDecoder(r.Body).Decode(&routes)
	e.Reload(routes)
	w.WriteHeader(http.StatusNoContent)
}

func (e *DynamicMuxEngine) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	e.router.Load().ServeHTTP(w, r)
}
