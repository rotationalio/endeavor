package web

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
)

const (
	serverStatusOK          = "OK"
	serverStatusNotReady    = "Not Ready"
	serverStatusUnhealthy   = "Unhealthy"
	serverStatusMaintenance = "Maintenance"
)

// Status returns the status of the server.
func (s *Server) Status(c *gin.Context) {
	var state string
	s.RLock()
	switch {
	case s.healthy && s.ready:
		state = serverStatusOK
	case s.healthy && !s.ready:
		state = serverStatusNotReady
	case !s.healthy:
		state = serverStatusUnhealthy
	}
	s.RUnlock()

	c.JSON(http.StatusOK, &api.StatusReply{
		Status:  state,
		Version: pkg.Version(false),
		Uptime:  time.Since(s.started).String(),
	})
}
