package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) ListIntegrations(c *gin.Context) {
	var (
		err    error
		in     *api.IntegrationListQuery
		cursor *models.ULIDCursor
		page   *models.IntegrationsPage
		out    *api.IntegrationList
	)

	// Parse URL parameters from the input request.
	in = &api.IntegrationListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse integration list query"))
		return
	}

	// Get cursor for pagination requests.
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch list of integrations from the store.
	if page, err = s.store.ListIntegrations(c.Request.Context(), cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list integrations"))
		return
	}

	// Convert integration page to an API response.
	if out, err = api.NewIntegrationList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process integration list request"))
		return
	}
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/integrations/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateIntegration(c *gin.Context) {
	var (
		err         error
		in          *api.Integration
		integration *models.Integration
		out         *api.Integration
	)

	// Bind request body to the integration model.
	in = &api.Integration{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse integration data"))
		return
	}

	// Validate create request.
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert API type to the integration database model.
	if integration, err = in.ToModel(); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid integration data"))
		return
	}

	// Create integration in the store.
	if err = s.store.CreateIntegration(c.Request.Context(), integration); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("integration already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create integration"))
		return
	}

	// Convert integration to API type.
	if out, err = api.NewIntegration(integration); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process created integration"))
		return
	}

	// Send integration created event if this is an HTMX request.
	if htmx.TriggerCreateEvent(c, htmx.HTMXIntegration) {
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) GetIntegration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) UpdateIntegration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) DeleteIntegration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}
