package server

// Auth type HTMX routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

const (
	listAuthTypesTemplate            = "workspace/governance/partials/auth_types/select.html"
	authTypeCredentialInputsTemplate = "workspace/governance/partials/providers/auth_inputs.html"
)

// Returns the static auth-type select options.
//
// NOTE: the handler func is initialized when the route is created and that is when the
// HTMX template is rendered. The rendered template is essentially cached into memory
// and returned as fast as possible.
//
// NOTE: if the template is incorrect then this method will panic when routes are created.
func (s *Server) ListAuthTypes() HandlerFunc {
	cached := s.CacheTemplate(
		listAuthTypesTemplate,
		scene.New(nil).WithAPIData(api.NewAuthTypeSelectList()),
	)

	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		c.DataFromReader(http.StatusOK, cached.ContentLength(), cached.ContentType(), cached.Reader(), nil)
		return nil
	}
}

// Returns cached auth credential inputs for a single auth type.
// HTMX Only Endpoint.
//
// NOTE: the handler func is initialized when the route is created and that is when the
// HTMX template is rendered. The rendered template is essentially cached into memory
// and returned as fast as possible.
//
// NOTE: if the template is incorrect then this method will panic when routes are created.
func (s *Server) RetrieveAuthTypeCredential() HandlerFunc {
	cached := make(
		map[auth.Type]*web.CachedResponse,
		len(api.AvailableAuthTypes),
	)

	for _, availableType := range api.AvailableAuthTypes {
		cached[availableType] = s.CacheTemplate(
			authTypeCredentialInputsTemplate,
			scene.New(nil).WithAPIData(api.AuthCredentialOptionsFor(availableType)),
		)
	}

	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			ok       bool
			err      error
			authType auth.Type
			inputs   *web.CachedResponse
		)

		if authType, err = auth.ParseType(c.Param("auth_type")); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse auth type")
		}

		if inputs, ok = cached[authType]; !ok {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "auth type not found")
		}

		c.DataFromReader(http.StatusOK, inputs.ContentLength(), inputs.ContentType(), inputs.Reader(), nil)
		return nil
	}
}
