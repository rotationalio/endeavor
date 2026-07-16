package htmx

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
)

// Only is a middleware that checks if the request is an HTMX request, if not it returns
// an 406 Not Acceptable error. with the annotation that the endpoint is only available
// to user interface requests. Any endpoint that uses this middleware should not
// be documented in the API documentation.
func Only(c *gin.Context) {
	if !IsHTMXRequest(c) {

		// NOTE: no error logging is done here to prevent log spam.
		// NOTE: the trace span is not updated or closed here to prevent trace spam.
		reply := api.Reply{
			Success: false,
			Error:   errors.ErrHTMXOnly.Error(),
		}

		c.AbortWithStatusJSON(http.StatusNotAcceptable, reply)
		return
	}

	// Continue handling the request.
	c.Next()
}
