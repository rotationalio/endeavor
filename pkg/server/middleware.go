package server

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
)

// If the server is in maintenance mode, aborts the current request and renders the
// maintenance mode page instead. Returns nil if not in maintenance mode.
func (s *Server) Maintenance() gin.HandlerFunc {
	if s.conf.Maintenance {
		return func(c *gin.Context) {
			_, _, spanEnd := newSpan(c, "api.maintenance")
			defer func() { spanEnd("served maintenance response", nil) }()

			c.Negotiate(http.StatusServiceUnavailable, gin.Negotiate{
				Offered: []string{binding.MIMEJSON, binding.MIMEHTML},
				Data: &api.StatusReply{
					Status:  serverStatusMaintenance,
					Version: pkg.Version(false),
					Uptime:  time.Since(s.started).String(),
				},
				HTMLName: "errors/maintenance/index.html",
			})
			c.Abort()
		}
	}
	return func(c *gin.Context) { c.Next() }
}

// Adds a parameter to the context for the given key and value
// based on the route middleware definition.
func SetParam(key, value string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(key, value)
		c.Next()
	}
}
