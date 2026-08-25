package server

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/mcp/refresh"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	oauthstore "go.rtnl.ai/endeavor/pkg/store/oauth"
	oauthadapter "go.rtnl.ai/endeavor/pkg/store/oauth/adapter"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

func (s *Server) ListIntegrations(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		out  *api.IntegrationList
		herr *errors.HTTPError
	)

	out, herr = s.fetchIntegrationList(ctx, c)
	if herr != nil {
		return herr
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

func (s *Server) ListIntegrationOptions(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		out  *api.IntegrationList
		herr *errors.HTTPError
	)

	out, herr = s.fetchIntegrationList(ctx, c)
	if herr != nil {
		return herr
	}

	selectedIntegrationID, err := ulid.Parse(c.Query("integration_id"))
	if err != nil {
		selectedIntegrationID = ulid.ULID{}
	}

	data := scene.New(c).WithAPIData(out)
	data["SelectedIntegrationID"] = selectedIntegrationID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/options.html",
		HTMLData: data,
	})
	return nil
}

func (s *Server) fetchIntegrationList(ctx context.Context, c *gin.Context) (out *api.IntegrationList, _ *errors.HTTPError) {
	var (
		err          error
		in           *api.IntegrationListQuery
		integrations []*models.Integration
	)

	in = &api.IntegrationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return nil, api.Error(http.StatusBadRequest, err, "could not parse integration list query")
	}

	if integrations, err = s.store.ListIntegrations(ctx, in.Filter(DefaultListOrder)); err != nil {
		return nil, s.ReplyStoreError(err, resource.Integration)
	}

	if out, err = api.NewIntegrationList(integrations, paging.NewPage(&in.PageQuery)); err != nil {
		return nil, api.Error(http.StatusInternalServerError, err, "could not process integration list request")
	}

	return out, nil
}

func (s *Server) CreateIntegration(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		in          *api.Integration
		integration *models.Integration
		out         *api.Integration
	)

	in = &api.Integration{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse integration data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "")
	}

	if integration, err = in.Model(); err != nil {
		return api.Error(http.StatusBadRequest, err, "invalid integration data")
	}

	if err = s.store.CreateIntegration(ctx, integration); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			return api.Error(http.StatusConflict, err, "integration already exists")
		}
		return s.ReplyStoreError(err, resource.Integration)
	}

	if _, err = daikon.Enqueue(
		teltrace.DetachContextForAsync(ctx),
		&refresh.IntegrationRefreshTask{IntegrationID: integration.ID},
	); err != nil {
		rlog.WarnAttrs(ctx, "could not queue integration refresh task after creating the integration",
			slog.Any("err", err),
			slog.String("integration_id", integration.ID.String()),
		)

		teltrace.AddSpanEvent(ctx, "api.integration_refresh.queue_failed",
			attrs.ULID(resource.Integration, integration.ID),
			attrs.String("api.operation", "createIntegration"),
		)
		return api.Error(http.StatusInternalServerError, err, "could not refresh integration")
	}

	if out, err = api.NewIntegration(integration); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process created integration")
	}

	if htmx.IsHTMXRequest(c) {
		htmx.Redirect(c, http.StatusSeeOther, "/tools/"+integration.ID.String())
		return nil
	}

	c.JSON(http.StatusCreated, out)
	return nil
}

func (s *Server) RetrieveIntegration(ctx context.Context, c *gin.Context) *errors.HTTPError {
	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	out, herr := s.retrieveIntegration(ctx, c, id)
	if herr != nil {
		return herr
	}

	// Pass the OAuth complete flag to the template, if it is set, so we avoid
	// showing the login button while we refresh the integration in the background.
	data := scene.New(c).WithAPIData(out)
	data["OAuthComplete"] = c.Query("oauth") == "complete"

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/single.html",
		HTMLData: data,
	})
	return nil
}

func (s *Server) IntegrationCard(ctx context.Context, c *gin.Context) *errors.HTTPError {
	id, err := ulid.Parse(c.Query("available_capabilities.integration"))
	if err != nil {
		return api.Error(http.StatusNotFound, err, "integration not found")
	}

	out, herr := s.retrieveIntegration(ctx, c, id)
	if herr != nil {
		return herr
	}

	selectedTools := make(map[string]bool)
	allToolsSelected := false

	// Check for tools selected on the experiment via experiment_tools associations so
	// the tools card can render checkbox state consistently.
	if experimentID, err := ulid.Parse(c.Query("experiment_id")); err == nil && !experimentID.IsZero() {
		toolRows, listErr := s.store.ListExperimentTools(c.Request.Context(), filter.Where("experiment_id", filter.Eq, experimentID))
		if listErr == nil && len(toolRows) > 0 {
			for _, row := range toolRows {
				selectedTools[row.ToolID.String()] = true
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

	data := scene.New(c).WithAPIData(out)
	data["SelectedTools"] = selectedTools
	data["AllToolsSelected"] = allToolsSelected

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/card.html",
		HTMLData: data,
	})
	return nil
}

func (s *Server) retrieveIntegration(ctx context.Context, c *gin.Context, id ulid.ULID) (out *api.Integration, _ *errors.HTTPError) {
	var (
		err          error
		storeErrName = resource.Integration
		integration  *models.Integration
		prompts      []*models.MCPPrompt
		resources    []*models.MCPResource
		tools        []*models.MCPTool
	)

	err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
		if integration, terr = tx.RetrieveIntegration(id); terr != nil {
			storeErrName = resource.Integration
			return terr
		}

		capabilityFilter := filter.Where("integration_id", filter.Eq, integration.ID)

		var promptsCursor tidal.Cursor[*models.MCPPrompt]
		if promptsCursor, terr = tx.ListMCPPrompts(capabilityFilter); terr != nil {
			storeErrName = resource.IntegrationPrompt
			return terr
		}
		prompts, terr = promptsCursor.List()
		_ = promptsCursor.CloseRows()
		if terr != nil {
			storeErrName = resource.IntegrationPrompt
			return terr
		}

		var resourcesCursor tidal.Cursor[*models.MCPResource]
		if resourcesCursor, terr = tx.ListMCPResources(capabilityFilter); terr != nil {
			storeErrName = resource.IntegrationResource
			return terr
		}
		resources, terr = resourcesCursor.List()
		_ = resourcesCursor.CloseRows()
		if terr != nil {
			storeErrName = resource.IntegrationResource
			return terr
		}

		var toolsCursor tidal.Cursor[*models.MCPTool]
		if toolsCursor, terr = tx.ListMCPTools(capabilityFilter); terr != nil {
			storeErrName = resource.IntegrationTool
			return terr
		}
		tools, terr = toolsCursor.List()
		_ = toolsCursor.CloseRows()
		if terr != nil {
			storeErrName = resource.IntegrationTool
			return terr
		}

		if terr = tx.LoadMCPToolAssociations(tools, integration); terr != nil {
			storeErrName = resource.IntegrationTool
			return terr
		}
		return nil
	})
	if err != nil {
		return nil, s.ReplyStoreError(err, storeErrName)
	}

	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		c.HTML(http.StatusOK, "components/modals/delete.html",
			scene.New(c).WithResource(
				resource.Integration,
				integration.Name,
				"/v2/integrations/"+integration.ID.String(),
			),
		)
		return nil, nil
	}

	apiPrompts := make([]*api.MCPPrompt, 0, len(prompts))
	for _, prompt := range prompts {
		var outPrompt *api.MCPPrompt
		if outPrompt, err = api.NewPrompt(prompt); err != nil {
			return nil, api.Error(http.StatusInternalServerError, err, "could not process integration prompts")
		}
		apiPrompts = append(apiPrompts, outPrompt)
	}

	apiResources := make([]*api.MCPResource, 0, len(resources))
	for _, resource := range resources {
		var outResource *api.MCPResource
		if outResource, err = api.NewResource(resource); err != nil {
			return nil, api.Error(http.StatusInternalServerError, err, "could not process integration resources")
		}
		apiResources = append(apiResources, outResource)
	}

	apiTools := make([]*api.MCPTool, 0, len(tools))
	for _, tool := range tools {
		var outTool *api.MCPTool
		if outTool, err = api.NewTool(tool); err != nil {
			return nil, api.Error(http.StatusInternalServerError, err, "could not process integration tools")
		}
		apiTools = append(apiTools, outTool)
	}

	if out, err = api.NewIntegrationDetail(integration, apiPrompts, apiResources, apiTools); err != nil {
		return nil, api.Error(http.StatusInternalServerError, err, "could not process integration data")
	}
	return out, nil
}

func (s *Server) UpdateOrPatchIntegration(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		id          ulid.ULID
		in          *api.IntegrationRequest
		integration *models.Integration
		out         *api.Integration
	)
	if id, err = api.ParseULID("id", c.Param("id")); err != nil {
		return api.Error(http.StatusNotFound, err, "could not parse object ID")
	}

	in = &api.IntegrationRequest{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse integration data")
	}

	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate integration data")
	}

	if integration, err = s.store.RetrieveIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}
	oldEndpoint := integration.Endpoint.String
	in.Merge(integration)
	endpointChanged := oldEndpoint != integration.Endpoint.String
	if endpointChanged {
		integration.AuthType = auth.TypeUnknown
		integration.Status = types.StatusPending
	}

	if err = s.store.UpdateIntegration(ctx, integration); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	// If the resource endpoint changed, we need to delete any associated grants.
	if endpointChanged && oldEndpoint != "" {
		key := oauthstore.GrantKey{
			OwnerKind: oauth.OwnerKindIntegration,
			OwnerID:   integration.ID,
			Resource:  oldEndpoint,
		}
		err = oauthadapter.New(s.store).DeleteGrantConfiguration(ctx, key)
		if err != nil && !errors.Is(err, errors.ErrNotFound) {
			return s.ReplyStoreError(err, resource.Integration)
		}
	}

	// If the client ID and/or secret changed, reconfigure the OAuth client.
	if in.Credentials != nil {
		err = mcp.ConfigureIntegrationOAuth(ctx, integration.ID, oauth.ClientCredentials{
			ClientID:     in.Credentials.ClientID,
			ClientSecret: in.Credentials.ClientSecret,
		})
		if err != nil {
			return oauthHTTPError(err, "could not configure OAuth client")
		}
	}

	if endpointChanged || in.Credentials != nil {
		if herr := s.enqueueIntegrationRefresh(ctx, integration.ID, "updateIntegration"); herr != nil {
			return herr
		}
	}

	if out, err = api.NewIntegration(integration); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process updated integration")
	}

	if htmx.TriggerUpdateEvent(c, resource.Integration) {
		return nil
	}

	c.JSON(http.StatusOK, out)
	return nil
}

// Queues immediate discovery after a user-controlled integration change.
func (s *Server) enqueueIntegrationRefresh(
	ctx context.Context,
	integrationID ulid.ULID,
	operation string,
) *errors.HTTPError {
	if _, err := daikon.Enqueue(
		teltrace.DetachContextForAsync(ctx),
		&refresh.IntegrationRefreshTask{IntegrationID: integrationID},
	); err != nil {
		rlog.WarnAttrs(ctx, "could not queue integration refresh task",
			slog.Any("err", err),
			slog.String("integration_id", integrationID.String()),
		)
		teltrace.AddSpanEvent(ctx, "api.integration_refresh.queue_failed",
			attrs.ULID(resource.Integration, integrationID),
			attrs.String("api.operation", operation),
		)
		return api.Error(http.StatusInternalServerError, err, "could not refresh integration")
	}
	return nil
}

func (s *Server) DeleteIntegration(ctx context.Context, c *gin.Context) *errors.HTTPError {
	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	if err := s.store.DeleteIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	if htmx.TriggerDeleteEvent(c, resource.Integration) {
		return nil
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

// Limit integration refreshes to 1 time per refreshLimitWindow.
const refreshLimitWindow = 15 * time.Second

// Enqueues manual catalog discovery unless the integration completed a refresh
// within the short duplicate-suppression window.
func (s *Server) RefreshIntegration(ctx context.Context, c *gin.Context) *errors.HTTPError {
	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	integration, err := s.store.RetrieveIntegration(ctx, id)
	if err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	insideLimitWindow := time.Now().Before(integration.LastRefresh.Time().Add(refreshLimitWindow))
	if !integration.LastRefresh.IsZero() && insideLimitWindow {
		// Don't schedule a refresh, it's too soon.
		if htmx.IsHTMXRequest(c) {
			c.JSON(http.StatusNoContent, nil)
		} else {
			c.JSON(http.StatusOK, nil)
		}
		return nil
	}

	if _, err = daikon.Enqueue(teltrace.DetachContextForAsync(ctx), &refresh.IntegrationRefreshTask{
		IntegrationID: id,
	}); err != nil {
		rlog.WarnAttrs(ctx, "could not queue integration refresh task manually",
			slog.Any("err", err),
			slog.String("integration_id", id.String()),
		)
		teltrace.AddSpanEvent(ctx, "api.integration_refresh.queue_failed",
			attrs.ULID(resource.Integration, id),
			attrs.String("api.operation", "refreshIntegration"),
		)
		return api.Error(http.StatusInternalServerError, err, "could not refresh integration")
	}

	// HTMX clients delay reloading the detail partial (see tools/partials/single.html)
	// so the queued refresh task can run first; do not send integration-updated here.
	if htmx.IsHTMXRequest(c) {
		c.JSON(http.StatusNoContent, nil)
		return nil
	}

	c.JSON(http.StatusOK, nil)
	return nil
}
