package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/pagination"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

func (s *Server) ListIntegrations(c *gin.Context) {
	out, err := s.fetchIntegrationList(c)
	if err != nil {
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) ListIntegrationOptions(c *gin.Context) {
	out, err := s.fetchIntegrationList(c)
	if err != nil {
		return
	}

	// Pass the selected integration ID to the context if one was selected.
	selectedIntegrationID, err := ulid.Parse(c.Query("integration_id"))
	if err != nil {
		selectedIntegrationID = ulid.ULID{}
	}

	ctx := scene.New(c).WithAPIData(out)
	ctx["SelectedIntegrationID"] = selectedIntegrationID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/options.html",
		HTMLData: ctx,
	})
}

func (s *Server) fetchIntegrationList(c *gin.Context) (out *api.IntegrationList, err error) {
	var (
		in     *api.IntegrationListQuery
		cursor *models.ULIDCursor
		page   *models.IntegrationsPage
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

	return out, nil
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
	if integration, err = in.Model(); err != nil {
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

	// Queue an integration refresh task immediately
	if err := s.tasks.Queue(
		&mcp.IntegrationRefreshTask{
			Store:         s.store,
			IntegrationID: integration.ID,
		},
		radish.WithRetries(3),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		log.Warn().Err(err).Str("integration_id", integration.ID.String()).Msg("could not queue integration refresh task after creating the integration")
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not refresh integration"))
		return
	}

	// Convert integration to API type.
	if out, err = api.NewIntegration(integration); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process created integration"))
		return
	}

	// Send HTMX redirect header to navigate to the integration detail page if this is an HTMX request.
	if htmx.IsHTMXRequest(c) {
		htmx.Redirect(c, http.StatusSeeOther, "/tools/"+integration.ID.String())
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) GetIntegration(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse integration ID from the URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}

	out, err := s.fetchIntegration(c, id)
	if err != nil {
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) GetIntegrationCard(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	if id, err = ulid.Parse(c.Query("available_capabilities.integration")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}

	out, err := s.fetchIntegration(c, id)
	if err != nil {
		return
	}

	ctx := scene.New(c).WithAPIData(out)

	selectedTools := make(map[string]bool)
	allToolsSelected := false

	// Check for any tools that have been selected for an experiment that is in the draft state.
	// This will allow the partial to handle the checked state for checkboxes.
	if experimentID, err := ulid.Parse(c.Query("experiment_id")); err == nil && !experimentID.IsZero() {
		if experiment, err := s.store.RetrieveExperiment(c.Request.Context(), experimentID); err == nil {
			if experiment.AvailableCapabilities != nil && len(experiment.AvailableCapabilities.Tools) > 0 {
				for _, toolID := range experiment.AvailableCapabilities.Tools {
					selectedTools[toolID.String()] = true
				}

				// The experiment form has a Select All checkbox. If all of the tools have been
				// selected this will make it easier to determine if that checkbox will need to be checked as well.
				allToolsSelected = true
				for _, tool := range out.Tools {
					if !selectedTools[tool.ID.String()] {
						allToolsSelected = false
						break
					}
				}
			}
		}
	}

	ctx["SelectedTools"] = selectedTools
	ctx["AllToolsSelected"] = allToolsSelected

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/card.html",
		HTMLData: ctx,
	})
}

func (s *Server) fetchIntegration(c *gin.Context, id ulid.ULID) (out *api.Integration, err error) {
	var (
		integration  *models.Integration
		cursor       *models.ULIDCursor
		prompts      []*models.MCPPrompt
		promptPage   *models.MCPPromptPage
		resources    []*models.MCPResource
		resourcePage *models.MCPResourcePage
		tools        []*models.MCPTool
		toolPage     *models.MCPToolPage
	)

	// Fetch integration from the store.
	if integration, err = s.store.RetrieveIntegration(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("integration not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve integration"))
		return
	}

	// Create a new cursor for pagination requests with the default page size.
	// List store transactions for prompts, resources, and tools require a cursor to be provided.
	cursor = models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

	// Get the prompt, resource, and tool primitives for the integration.
	promptPage, err = s.store.ListMCPPrompts(c.Request.Context(), integration.ID, cursor)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list integration prompts"))
		return
	}
	prompts = promptPage.Prompts

	resourcePage, err = s.store.ListMCPResources(c.Request.Context(), integration.ID, cursor)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list integration resources"))
		return
	}
	resources = resourcePage.Resources

	toolPage, err = s.store.ListMCPTools(c.Request.Context(), integration.ID, cursor)
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list integration tools"))
		return
	}
	tools = toolPage.Tools

	// Set the prompts, resources, and tools on the integration model.
	integration.SetPrompts(prompts)
	integration.SetResources(resources)
	integration.SetTools(tools)

	// Check for delete integration HTMX request.
	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "tool", integration.Name, "/v1/integrations/"+integration.ID.String())
		return
	}

	// Convert integration to API type.
	if out, err = api.NewIntegrationDetail(integration); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process integration data"))
		return
	}

	return out, nil
}

func (s *Server) UpdateIntegration(c *gin.Context) {
	var (
		err         error
		id          ulid.ULID
		in          *api.Integration
		integration *models.Integration
		out         *api.Integration
	)

	// Parse integration ID from URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}

	// Bind request body to the integration model.
	in = &api.Integration{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse integration data"))
		return
	}

	// The request ID must match the URL param.
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate integration data.
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert API type to the integration database model.
	if integration, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid integration data"))
		return
	}

	integration.ID = id

	// Update the integration in the store.
	if err = s.store.UpdateIntegration(c.Request.Context(), integration); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("integration not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update integration"))
		return
	}

	// Convert the integration to the API type.
	if out, err = api.NewIntegration(integration); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated integration"))
		return
	}

	// Send integration updated event if this is an HTMX request.
	if htmx.TriggerUpdateEvent(c, htmx.HTMXIntegration) {
		return
	}

	c.JSON(http.StatusOK, out)
}

func (s *Server) DeleteIntegration(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse integration ID from URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}

	// Delete integration from the store.
	if err = s.store.DeleteIntegration(c.Request.Context(), id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("integration not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete integration"))
		return
	}

	// Send integration deleted event if this is an HTMX request.
	if htmx.TriggerDeleteEvent(c, htmx.HTMXIntegration) {
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (s *Server) RefreshIntegration(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse integration ID from the URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}

	// Queue an integration refresh task
	if err := s.tasks.Queue(
		&mcp.IntegrationRefreshTask{
			Store:         s.store,
			IntegrationID: id,
		},
		radish.WithRetries(3),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		log.Warn().Err(err).Str("integration_id", id.String()).Msg("could not queue integration refresh task manually")
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not refresh integration"))
		return
	}

	// Redirect back to the tools detail page
	c.Redirect(http.StatusTemporaryRedirect, "/tools/"+id.String())
}
