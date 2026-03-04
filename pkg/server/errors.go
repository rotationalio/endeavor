package server

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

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

// Log the error and return an appropriate response to the client. If HTML is requested
// in the Accept header then a 500 error page is returned. If JSON is requested then
// the error is rendered as a JSON response.
func (s *Server) Error(c *gin.Context, err error) {
	if err != nil {
		c.Error(err)
	}

	c.Negotiate(http.StatusInternalServerError, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLName: "errors/status/500.html",
		HTMLData: scene.New(c).Error(err),
		JSONData: api.Error(err),
	})
}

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

// HTTPError is a custom error type that allows us to return an HTTP status code and
// a JSON reply from a function. This is useful for functions that need to indicate
// what to return in a gin handler without having to accept the gin context.
type HTTPError struct {
	code  int
	err   error
	reply api.Reply
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("[%d] %s", e.code, e.reply.Error)
}

func (e *HTTPError) Unwrap() error {
	return e.err
}
