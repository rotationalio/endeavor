package server

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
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

	// Prefer an explicit integration_id; otherwise restore from the experiment's saved tools.
	selectedIntegrationID, err := ulid.Parse(c.Query("integration_id"))
	if err != nil {
		selectedIntegrationID = ulid.ULID{}
	}

	experimentID, expErr := ulid.Parse(c.Query("experiment_id"))
	if expErr != nil {
		experimentID = ulid.ULID{}
	}
	if selectedIntegrationID.IsZero() && !experimentID.IsZero() {
		selectedIntegrationID = s.integrationIDForExperiment(ctx, experimentID)
	}

	data := scene.New(c).WithAPIData(out)
	data["SelectedIntegrationID"] = selectedIntegrationID
	data["ExperimentID"] = experimentID

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/options.html",
		HTMLData: data,
	})
	return nil
}

// integrationIDForExperiment returns the integration that owns the experiment's first
// saved tool, or a zero ULID when none are selected.
func (s *Server) integrationIDForExperiment(ctx context.Context, experimentID ulid.ULID) ulid.ULID {
	toolRows, err := s.store.ListExperimentTools(ctx, filter.Where("experiment_id", filter.Eq, experimentID))
	if err != nil || len(toolRows) == 0 {
		return ulid.ULID{}
	}

	tool, err := s.store.RetrieveMCPTool(ctx, toolRows[0].ToolID)
	if err != nil {
		return ulid.ULID{}
	}
	return tool.IntegrationID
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
	if s.oauth != nil {
		for _, integration := range out.Integrations {
			if herr := s.setOAuthConfigured(ctx, integration.ID, integration); herr != nil {
				return nil, herr
			}
		}
	}

	return out, nil
}

func (s *Server) CreateIntegration(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err         error
		in          *api.IntegrationRequest
		integration *models.Integration
		out         *api.Integration
	)

	in = &api.IntegrationRequest{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse integration data")
	}

	if err = in.ValidateCreate(); err != nil {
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

	if in.Credentials != nil {
		err = configureIntegrationOAuth(ctx, integration.ID, in.Credentials)
		if err != nil {
			if statusErr := s.store.UpdateIntegrationStatus(ctx, integration.ID, types.StatusRegRequired); statusErr != nil {
				return s.ReplyStoreError(statusErr, resource.Integration)
			}
			integration.Status = types.StatusRegRequired
		} else {
			integration.AuthType = auth.TypeOAuth2Token
		}
	}

	if in.Credentials == nil || integration.Status != types.StatusRegRequired {
		if herr := s.enqueueIntegrationRefresh(ctx, integration.ID, "createIntegration"); herr != nil {
			return herr
		}
	}

	if out, err = api.NewIntegration(integration); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process created integration")
	}
	if herr := s.setOAuthConfigured(ctx, integration.ID, out); herr != nil {
		return herr
	}

	if htmx.IsHTMXRequest(c) {
		htmx.Redirect(c, http.StatusSeeOther, "/tools/"+integration.ID.String())
		return nil
	}

	c.JSON(http.StatusCreated, out)
	return nil
}

const (
	integrationDetailTemplate = "workspace/tools/partials/single.html"
	integrationEditTemplate   = "workspace/tools/forms/edit.html"
	integrationOAuthTemplate  = "workspace/tools/forms/oauth.html"
	integrationDeleteTemplate = "components/modals/delete.html"
)

func (s *Server) RetrieveIntegration(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			id    ulid.ULID
			model *models.Integration
			out   *api.Integration
			err   error
		)

		if id, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}

		if model, err = s.store.RetrieveIntegration(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Integration)
		}

		if out, err = api.NewIntegration(model); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not process integration data")
		}

		// Delete template only needs the integration's name and ID.
		if htmlName == integrationDeleteTemplate {
			data := scene.New(c).
				WithResource(resource.Integration, out.Name, "/v2/integrations/"+model.ID.String()).
				WithAPIData(out)
			c.Negotiate(http.StatusOK, gin.Negotiate{
				Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
				Data:     out,
				HTMLName: htmlName,
				HTMLData: data,
			})
			return nil
		}

		// Load the integration's capabilities if the HTML name matches the detail template.
		if htmlName == integrationDetailTemplate {
			if herr = s.loadIntegrationCapabilities(ctx, model, out); herr != nil {
				return herr
			}
		}

		// Set the OAuth configured flag if the integration is configured for OAuth.
		if herr = s.setOAuthConfigured(ctx, model.ID, out); herr != nil {
			return herr
		}

		data := scene.New(c).WithAPIData(out)
		if htmlName == integrationDetailTemplate {
			// Pass the polling interval to the detail template based on the
			// current integration status.
			data["StatusPollingIntervalSeconds"] = int64(integrationStatusPollingInterval(out.Status) / time.Second)
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: data,
		})
		return nil
	}
}

// IntegrationStatus renders the lightweight HTMX-only status fragment for an
// integration without exposing a view selector on the API route.
func (s *Server) IntegrationStatus(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id    ulid.ULID
		err   error
		model *models.Integration
		out   *api.Integration
	)

	if id, herr = ParseULID(c, "id"); herr != nil {
		return herr
	}

	if model, err = s.store.RetrieveIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	if out, err = api.NewIntegration(model); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process integration status")
	}

	if herr = s.setOAuthConfigured(ctx, model.ID, out); herr != nil {
		return herr
	}

	if !model.LastRefresh.IsZero() {
		age := time.Since(model.LastRefresh.Time())
		if age >= 0 && age <= integrationSyncEventGrace {
			c.Header(htmx.HXTrigger, "integration-synced")
		}
	}

	data := scene.New(c).WithAPIData(out)
	data["StatusPollingIntervalSeconds"] = int64(integrationStatusPollingInterval(out.Status) / time.Second)
	c.HTML(http.StatusOK, "workspace/tools/components/status.html", data)
	return nil
}

func (s *Server) IntegrationCard(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id    ulid.ULID
		model *models.Integration
		out   *api.Integration
		err   error
	)

	if id, err = ulid.Parse(c.Query("available_capabilities.integration")); err != nil {
		return api.Error(http.StatusNotFound, err, "integration not found")
	}

	if model, err = s.store.RetrieveIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	if out, err = api.NewIntegration(model); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process integration data")
	}

	if herr = s.loadIntegrationCapabilities(ctx, model, out); herr != nil {
		return herr
	}

	if herr = s.setOAuthConfigured(ctx, model.ID, out); herr != nil {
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

// Loads the capability catalog on the [api.Integration].
func (s *Server) loadIntegrationCapabilities(ctx context.Context, model *models.Integration, out *api.Integration) *errors.HTTPError {
	var (
		err          error
		storeErrName = resource.Integration
		prompts      []*models.MCPPrompt
		resources    []*models.MCPResource
		tools        []*models.MCPTool
	)

	err = s.store.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
		capabilityFilter := filter.Where("integration_id", filter.Eq, model.ID)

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

		if terr = tx.LoadMCPToolAssociations(tools, model); terr != nil {
			storeErrName = resource.IntegrationTool
			return terr
		}
		return nil
	})
	if err != nil {
		return s.ReplyStoreError(err, storeErrName)
	}

	// Hydrate the integration with prompts, resources, and tools if present.

	apiPrompts := make([]*api.MCPPrompt, 0, len(prompts))
	for _, prompt := range prompts {
		var outPrompt *api.MCPPrompt
		if outPrompt, err = api.NewPrompt(prompt); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not process integration prompts")
		}
		apiPrompts = append(apiPrompts, outPrompt)
	}

	apiResources := make([]*api.MCPResource, 0, len(resources))
	for _, resource := range resources {
		var outResource *api.MCPResource
		if outResource, err = api.NewResource(resource); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not process integration resources")
		}
		apiResources = append(apiResources, outResource)
	}

	apiTools := make([]*api.MCPTool, 0, len(tools))
	for _, tool := range tools {
		var outTool *api.MCPTool
		if outTool, err = api.NewTool(tool); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not process integration tools")
		}
		apiTools = append(apiTools, outTool)
	}

	out.Prompts = apiPrompts
	out.Resources = apiResources
	out.Tools = apiTools
	return nil
}

// Sets the OAuth configured flag on the [api.Integration] if the OAuth manager
// is available.
func (s *Server) setOAuthConfigured(ctx context.Context, integrationID ulid.ULID, out *api.Integration) *errors.HTTPError {
	if s.oauth == nil || out == nil {
		return nil
	}

	var configured bool
	var err error
	if configured, err = s.oauth.Configured(ctx, oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: integrationID}); err != nil {
		return oauthHTTPError(err, "could not load OAuth configuration status")
	}

	out.OAuthConfigured = configured
	return nil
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

	// The OAuth modal submits credentials without integration fields. Configure
	// that replacement before touching the integration row so a failed probe
	// leaves the existing integration and OAuth grant unchanged.
	oauthOnly := in.Credentials != nil && in.Name == nil && in.Endpoint == nil
	oauthConfigured := false
	if oauthOnly {
		if err = configureIntegrationOAuth(ctx, integration.ID, in.Credentials); err != nil {
			return oauthConfigurationHTTPError(err)
		}
		oauthConfigured = true
	}

	oldEndpoint := integration.Endpoint.String
	in.Merge(integration)
	endpointChanged := oldEndpoint != integration.Endpoint.String
	oldResource := ""
	if endpointChanged && s.oauth != nil {
		oldResource, err = s.oauth.GrantResource(ctx, oauth.Owner{
			Kind: oauth.OwnerKindIntegration,
			ID:   integration.ID,
		})
		if err != nil && !errors.Is(err, errors.ErrNotFound) {
			return oauthHTTPError(err, "could not load existing OAuth configuration")
		}
	}
	if endpointChanged {
		integration.AuthType = auth.TypeUnknown
		integration.Status = types.StatusPending
	}

	if !oauthOnly {
		if err = s.store.UpdateIntegration(ctx, integration); err != nil {
			return s.ReplyStoreError(err, resource.Integration)
		}
	}

	// If the resource endpoint changed, we need to delete any associated grants.
	if endpointChanged && oldResource != "" {
		key := oauthstore.GrantKey{
			OwnerKind: oauth.OwnerKindIntegration,
			OwnerID:   integration.ID,
			Resource:  oldResource,
		}
		err = oauthadapter.New(s.store).DeleteGrantConfiguration(ctx, key)
		if err != nil && !errors.Is(err, errors.ErrNotFound) {
			return s.ReplyStoreError(err, resource.Integration)
		}
	}

	// If the client ID and/or secret changed, reconfigure the OAuth client.
	if in.Credentials != nil && !oauthConfigured {
		err = configureIntegrationOAuth(ctx, integration.ID, in.Credentials)
		if err != nil {
			return oauthConfigurationHTTPError(err)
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

	if herr := s.setOAuthConfigured(ctx, integration.ID, out); herr != nil {
		return herr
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

	// Remove the integration's OAuth grant and token, but keep the registered
	// client so it can be reused if this server is added again.
	oauthStorage := oauthadapter.New(s.store)
	grant, grantErr := oauthStorage.LoadOwnerGrant(ctx, oauth.OwnerKindIntegration, id)
	if grantErr != nil && !errors.Is(grantErr, errors.ErrNotFound) {
		rlog.WarnAttrs(ctx, "could not load OAuth grant for deleted integration",
			slog.Any("error", grantErr),
			slog.String("integration_id", id.String()),
		)
	}

	if err := s.store.DeleteIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	if grant != nil {
		if grantErr = oauthStorage.DeleteGrantConfiguration(ctx, grant.Key); grantErr != nil &&
			!errors.Is(grantErr, errors.ErrNotFound) {
			rlog.WarnAttrs(ctx, "could not delete OAuth grant for deleted integration",
				slog.Any("error", grantErr),
				slog.String("integration_id", id.String()),
			)
		}
	}

	// A successful detail-page deletion should leave the user on the
	// integrations list. When already on the list page, retain the event-based
	// refresh so the list updates without a full-page navigation.
	if htmx.IsHTMXRequest(c) {
		currentURL, parseErr := url.Parse(c.GetHeader(htmx.HXCurrentURL))
		if parseErr == nil && strings.TrimRight(currentURL.Path, "/") == "/tools/"+id.String() {
			htmx.Redirect(c, http.StatusSeeOther, "/tools")
			return nil
		}
		if htmx.TriggerDeleteEvent(c, resource.Integration) {
			return nil
		}
	}

	c.JSON(http.StatusNoContent, nil)
	return nil
}

const (
	// Limit integration refreshes to 1 time per refreshLimitWindow.
	refreshLimitWindow = 15 * time.Second
	// Send a refresh event after the integration syncs within this window.
	integrationSyncEventGrace = 5 * time.Second
)

// integrationStatusPollingInterval returns a 2-second cadence while an
// integration is pending or initializing, 16 seconds while connected, and
// 64 seconds for every other lifecycle state.
func integrationStatusPollingInterval(status types.Status) time.Duration {
	switch status {
	case types.StatusPending, types.StatusInitializing:
		return 2 * time.Second
	case types.StatusConnected:
		return 16 * time.Second
	default:
		// Includes registration and auth required states, error states,
		// disconnected or disabled, etc.
		return 64 * time.Second
	}
}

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

	if err = s.store.UpdateIntegrationStatus(ctx, id, types.StatusPending); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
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

	// Wake the existing status poller immediately; it will observe the pending
	// state and then the recently completed refresh.
	if htmx.IsHTMXRequest(c) {
		c.Header(htmx.HXTrigger, "integration-refresh-started")
		c.JSON(http.StatusNoContent, nil)
		return nil
	}

	c.JSON(http.StatusOK, nil)
	return nil
}
