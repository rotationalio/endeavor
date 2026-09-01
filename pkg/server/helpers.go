package server

// Shared helpers for JSON-only APIv2 handlers.

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/gimlet/auth"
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

// ParseULID parses a required ULID path parameter and writes a standard APIv2 error reply.
func ParseULID(c *gin.Context, param string) (id ulid.ULID, _ *errors.HTTPError) {
	var err error
	if id, err = api.ParseULID(param, c.Param(param)); err != nil {
		return id, api.Error(http.StatusNotFound, err, "unknown endeavor resource id")
	}
	return id, nil
}

// userFromClaims returns the authenticated user ID from the request claims.
func userFromClaims(c *gin.Context) (ulid.ULID, *errors.HTTPError) {
	claims, err := auth.GetClaims(c)
	if err != nil {
		return ulid.ULID{}, api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}

	subjectType, userID, err := claims.SubjectID()
	if err != nil || subjectType != auth.SubjectUser || userID.IsZero() {
		return ulid.ULID{}, api.Error(http.StatusUnauthorized, err, "unable to determine user identity")
	}
	return userID, nil
}

// ParseIdentifier parses the required ULID or slug URL path parameter. If it fails to
// find either a valid ULID or a slug it returns a 404 not found error. The identifier
// returned is either the parsed ULID or a slug string.
func ParseIdentifier(c *gin.Context, param string) (id any, _ *errors.HTTPError) {
	var identifier string
	if identifier = c.Param(param); identifier == "" {
		return nil, api.Error(http.StatusNotFound, errors.ErrNotFound, "missing identifier for resource")
	}

	// First attempt to check if the identifier is a valid ULID.
	if uid, err := ulid.Parse(identifier); err == nil {
		return uid, nil
	}

	// If not, check if it is a valid slug.
	if err := slugify.Validate(identifier); err == nil {
		return identifier, nil
	}

	// Otherwise return a 404 not found error.
	return nil, api.Error(http.StatusNotFound, errors.ErrNotFound, "unknown identifier for resource")
}

//=============================================================================
// APIv2 Response Helpers
//=============================================================================

// ReplyHTTPError converts a generic error to a proper HTTP error response.
func (s *Server) ReplyHTTPError(err error, model resource.Resource) *errors.HTTPError {
	if err == nil {
		return nil
	}

	switch e := err.(type) {
	case *errors.HTTPError:
		return e
	default:
		return s.ReplyStoreError(err, model)
	}
}

// ReplyValidationError writes a validation error response.
func (s *Server) ReplyValidationError(c *gin.Context, err error) *errors.HTTPError {
	return api.Error(http.StatusUnprocessableEntity, err, "")
}

// ReplyStoreError maps store and domain errors to APIv2 HTTP responses.
func (s *Server) ReplyStoreError(err error, model resource.Resource) *errors.HTTPError {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, errors.ErrNotFound),
		errors.Is(err, errors.TidalErrNotFound):
		return api.Error(http.StatusNotFound, err, model.String()+" not found")
	case errors.Is(err, errors.ErrAlreadyExists),
		errors.Is(err, errors.TidalErrAlreadyExists):
		return api.Error(http.StatusConflict, err, model.String()+" already exists")
	case errors.Is(err, errors.ErrDeleteRestricted),
		errors.Is(err, errors.TidalErrDeleteRestricted):
		var restricted []resource.Resource
		switch model {
		case resource.Provider:
			restricted = []resource.Resource{resource.Environment}
		case resource.Agent:
			restricted = []resource.Resource{resource.Task}
		case resource.Release:
			restricted = []resource.Resource{resource.Generation}
		case resource.Experiment:
			restricted = []resource.Resource{resource.Generation}
		case resource.Media:
			restricted = []resource.Resource{resource.Generation, resource.TestCase}
		case resource.Model:
			restricted = []resource.Resource{resource.Experiment}
		case resource.Schema:
			restricted = []resource.Resource{resource.Experiment}
		case resource.TestCaseVersion:
			restricted = []resource.Resource{resource.Experiment}
		default:
			return api.Error(http.StatusConflict, err, model.String()+" cannot be deleted because other records depend on it")
		}
		resourceNames := make([]string, len(restricted))
		for i, r := range restricted {
			resourceNames[i] = r.DisplayName()
		}
		return api.Error(
			http.StatusConflict,
			err,
			fmt.Sprintf("Delete all associated %s records before deleting this %s", strings.Join(resourceNames, ", "), model.DisplayName()),
		)
	case errors.Is(err, errors.ErrDBReference),
		errors.Is(err, errors.TidalErrMissingReference):
		return api.Error(http.StatusUnprocessableEntity, err, model.String()+" references a related record that does not exist")
	default:
		return api.Error(http.StatusInternalServerError, err, "could not perform "+model.String()+" operation")
	}
}
