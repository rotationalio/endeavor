package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/ulid"
)

// v2TODO returns a JSON-only placeholder handler for unimplemented v2 endpoints.
func (s *Server) v2TODO(endpoint string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, api.Error(endpoint+" is not implemented"))
	}
}

// v2BindQuery parses a query payload and writes a standard APIv2 parse error reply.
func (s *Server) v2BindQuery(c *gin.Context, in any, msg string) bool {
	if err := c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(msg))
		return false
	}
	return true
}

// v2BindJSON parses a JSON payload and writes a standard APIv2 parse error reply.
func (s *Server) v2BindJSON(c *gin.Context, in any, msg string) bool {
	if err := c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(msg))
		return false
	}
	return true
}

// v2ParseID parses a required ULID path parameter and writes a standard APIv2 error reply.
func (s *Server) v2ParseID(c *gin.Context, param string) (ulid.ULID, bool) {
	id, err := api.ParseULID(param, c.Param(param))
	if err != nil {
		c.JSON(http.StatusBadRequest, api.Error(err))
		return ulid.ULID{}, false
	}

	return id, true
}
