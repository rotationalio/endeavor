package server

import (
	"go.rtnl.ai/endeavor/pkg/config"
	horizon "go.rtnl.ai/endeavor/pkg/horizon/handler"
)

// NewTaskRouteTestServer creates a minimal server for task route reload tests.
func NewTaskRouteTestServer(conf config.Config) *Server {
	return &Server{conf: conf}
}

// ReloadTaskRoutes exposes task route reload behavior to external server tests.
func ReloadTaskRoutes(s *Server) error {
	return s.reloadTaskRoutes()
}

// SetTaskZIPPath updates the task fixture archive path for tests.
func SetTaskZIPPath(s *Server, path string) {
	s.conf.Tasks.LoaderPath = path
}

// TaskRouteDispatch returns the current task route dispatch map for tests.
func TaskRouteDispatch(s *Server) map[string]horizon.Handler {
	return s.taskRouteDispatch
}
