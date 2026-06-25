package server

// Shared helpers for JSON-only APIv2 handlers.

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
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

// BindJSON parses a JSON payload and writes a standard APIv2 parse error reply.
func (s *Server) BindJSON(c *gin.Context, in any, msg string) *errors.HTTPError {
	if err := c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, msg)
	}
	return nil
}

// ParseULID parses a required ULID path parameter and writes a standard APIv2 error reply.
func (s *Server) ParseULID(c *gin.Context, param string) (id ulid.ULID, _ *errors.HTTPError) {
	var err error
	if id, err = api.ParseULID(param, c.Param(param)); err != nil {
		return id, api.Error(http.StatusBadRequest, err, "could not parse object ID")
	}
	return id, nil
}

// CheckIDMatch validates a payload ID against the path ID for update requests.
func (s *Server) CheckIDMatch(pathID, payloadID ulid.ULID) *errors.HTTPError {
	if err := checkULIDMatch(payloadID, pathID); err != nil {
		return api.Error(http.StatusBadRequest, err, "object ID mismatch")
	}
	return nil
}

// Return an error if the two ULIDs do not match or are null.
// TODO: once the v1 handlers are removed move this helper function into the CheckIDMatch method.
func checkULIDMatch(a, b ulid.ULID) error {
	if a.Compare(ulid.Null) == 0 {
		return ErrMissingID
	}

	if a.Compare(b) != 0 {
		return ErrIDMismatch
	}
	return nil
}

//=============================================================================
// APIv2 Response Helpers
//=============================================================================

// ReplyValidationError writes a validation error response.
func (s *Server) ReplyValidationError(c *gin.Context, err error) *errors.HTTPError {
	return api.Error(http.StatusUnprocessableEntity, err, "")
}

// ReplyStoreError maps store and domain errors to APIv2 HTTP responses.
func (s *Server) ReplyStoreError(err error, modelName string) *errors.HTTPError {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, errors.ErrNotFound),
		errors.Is(err, errors.TidalErrNotFound):
		return api.Error(http.StatusNotFound, err, modelName+" not found")
	case errors.Is(err, errors.ErrAlreadyExists),
		errors.Is(err, errors.TidalErrAlreadyExists):
		return api.Error(http.StatusConflict, err, modelName+" already exists")
	case errors.Is(err, errors.ErrDeleteRestricted),
		errors.Is(err, errors.TidalErrDeleteRestricted):
		return api.Error(http.StatusConflict, err, modelName+" cannot be deleted without first deleting associated resources")
	default:
		return api.Error(http.StatusInternalServerError, err, "could not perform "+modelName+" operation")
	}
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
