package routes

import (
	"net/http"
	"strconv"
)

const ReloadPath = "/_reload"

// Route is the shared route definition used by both experiments.
type Route struct {
	Method  string `json:"method"`
	Path    string `json:"path"`
	Message string `json:"message"`
}

func BenchmarkRoutes(count int) []Route {
	routes := make([]Route, count)
	for i := range routes {
		routes[i] = Route{
			Method:  http.MethodGet,
			Path:    "/route-" + strconv.Itoa(i),
			Message: "message-" + strconv.Itoa(i),
		}
	}
	return routes
}
