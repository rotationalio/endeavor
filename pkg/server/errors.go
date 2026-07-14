package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

// TODO: these should be moved to the errors package and not be hardcoded here.
var (
	ErrMissingID   = errors.New("resource id required for this operation")
	ErrIDMismatch  = errors.New("resource id does not match request id")
	ErrNotFound    = errors.New("resource not found")
	ErrNotAllowed  = errors.New("method not allowed")
	ErrNoTestCases = errors.New("no test cases found for this task")
	ErrNotAccepted = errors.New("the accepted formats are not offered by the server")
	ErrAPIOnly     = errors.New("this is an API-only endpoint, htmx requests are not supported")
	ErrHTMXOnly    = errors.New("this is a front-end support endpoint, API requests are not supported")
)

// Render the not found error page
func (s *Server) NotFound(c *gin.Context) {
	c.Negotiate(http.StatusNotFound, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLName: "errors/status/404.html",
		HTMLData: scene.New(c).Error(ErrNotFound),
		JSONData: api.NotFound,
	})
}

// Render the not allowed error page
func (s *Server) NotAllowed(c *gin.Context) {
	c.Negotiate(http.StatusMethodNotAllowed, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLName: "errors/status/405.html",
		HTMLData: scene.New(c).Error(ErrNotAllowed),
		JSONData: api.NotAllowed,
	})
}

// Render the internal server error page
func (s *Server) InternalError(c *gin.Context) {
	c.Negotiate(http.StatusInternalServerError, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLName: "errors/status/500.html",
		HTMLData: scene.New(c).Error(nil),
		JSONData: api.InternalError,
	})
}
