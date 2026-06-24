package server

// Shared helpers for JSON-only APIv2 handlers.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	pkgerrors "go.rtnl.ai/endeavor/pkg/errors"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// APIv2 Constants
//=============================================================================

// DefaultListOrder is the default order by clause for list requests for tidal
// filters.
const DefaultListOrder = "-created"

//=============================================================================
// APIv2 Request Parsing
//=============================================================================

// BindQuery parses a query payload and writes a standard APIv2 parse error reply.
func (s *Server) BindQuery(c *gin.Context, in any, msg string) bool {
	if err := c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(msg))
		return false
	}
	return true
}

// BindJSON parses a JSON payload and writes a standard APIv2 parse error reply.
func (s *Server) BindJSON(c *gin.Context, in any, msg string) bool {
	if err := c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(msg))
		return false
	}
	return true
}

// ParseULID parses a required ULID path parameter and writes a standard APIv2 error reply.
func (s *Server) ParseULID(c *gin.Context, param string) (ulid.ULID, bool) {
	id, err := api.ParseULID(param, c.Param(param))
	if err != nil {
		c.JSON(http.StatusBadRequest, api.Error(err))
		return ulid.ULID{}, false
	}

	return id, true
}

// CheckIDMatch validates a payload ID against the path ID for update requests.
func (s *Server) CheckIDMatch(c *gin.Context, pathID, payloadID ulid.ULID) bool {
	if err := checkULIDMatch(payloadID, pathID); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return false
	}
	return true
}

//=============================================================================
// APIv2 Response Helpers
//=============================================================================

// ReplyValidationError writes a validation error response.
func (s *Server) ReplyValidationError(c *gin.Context, err error) {
	c.Error(err)
	c.JSON(http.StatusUnprocessableEntity, api.Error(err))
}

// ReplyStoreError maps store and domain errors to APIv2 HTTP responses.
func (s *Server) ReplyStoreError(c *gin.Context, err error, conflictMsg, internalMsg string) bool {
	if err == nil {
		return false
	}

	switch {
	case pkgerrors.Is(err, pkgerrors.ErrNotFound),
		pkgerrors.Is(err, terrors.ErrNotFound):
		c.JSON(http.StatusNotFound, api.NotFound)
	case pkgerrors.Is(err, pkgerrors.ErrAlreadyExists),
		pkgerrors.Is(err, terrors.ErrAlreadyExists):
		c.JSON(http.StatusConflict, api.Error(conflictMsg))
	case pkgerrors.Is(err, pkgerrors.ErrDeleteRestricted),
		pkgerrors.Is(err, terrors.ErrDeleteRestricted):
		c.JSON(http.StatusConflict, api.Error(conflictMsg))
	default:
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error(internalMsg))
	}
	return true
}

//=============================================================================
// APIv2 Placeholders
//=============================================================================

// TODOHandler returns a JSON-only placeholder handler for unimplemented endpoints.
// func (s *Server) TODOHandler(endpoint string) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		c.JSON(http.StatusNotImplemented, api.Error(endpoint+" is not implemented"))
// 	}
// }
