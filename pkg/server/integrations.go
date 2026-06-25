package server

import (
	"context"
	"log/slog"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/pagination"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
	"go.rtnl.ai/x/rlog"
)

func (s *Server) ListIntegrations(c *gin.Context) {
	var (
		herr *errors.HTTPError
		out  *api.IntegrationList
	)
	ctx, _, spanEnd := newSpan(c, "api.listIntegrations")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed integrations", e)
	}()

	out, herr = s.fetchIntegrationList(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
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
	var (
		herr *errors.HTTPError
		out  *api.IntegrationList
	)
	ctx, _, spanEnd := newSpan(c, "api.listIntegrationOptions")
	defer func() {
		var e error
		if herr != nil && herr.Err != nil {
			e = herr.Err
		}
		spanEnd("listed integration options", e)
	}()

	out, herr = s.fetchIntegrationList(ctx, c)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

	// Pass the selected integration ID to the context if one was selected.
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
}

func (s *Server) fetchIntegrationList(ctx context.Context, c *gin.Context) (out *api.IntegrationList, _ *errors.HTTPError) {
	var (
		err    error
		in     *api.IntegrationListQuery
		cursor *models.ULIDCursor
		page   *models.IntegrationsPage
	)

	// Parse URL parameters from the input request.
	in = &api.IntegrationListQuery{}
	if err = c.BindQuery(in); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusBadRequest,
			Reply:  api.Error("could not parse integration list query"),
		}
	}

	// Get cursor for pagination requests.
	if cursor, err = in.Cursor(); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusUnprocessableEntity,
			Reply:  api.Error("could not parse integration list query"),
		}
	}

	// Fetch list of integrations from the store.
	if page, err = s.store.ListIntegrations(ctx, cursor); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not list integrations"),
		}
	}

	// Convert integration page to an API response.
	if out, err = api.NewIntegrationList(page); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process integration list request"),
		}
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
	ctx, _, spanEnd := newSpan(c, "api.createIntegration")
	defer func() { spanEnd("created integration", err) }()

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
	if err = s.store.CreateIntegration(ctx, integration); err != nil {
		if errors.Is(err, errors.ErrAlreadyExists) {
			c.JSON(http.StatusConflict, api.Error("integration already exists"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create integration"))
		return
	}

	// Queue an integration refresh task immediately
	if err = s.tasks.Queue(
		&mcp.IntegrationRefreshTask{
			Store:         s.store,
			IntegrationID: integration.ID,
		},
		radish.WithContext(teltrace.DetachContextForAsync(ctx)),
		radish.WithRetries(1),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		rlog.WarnAttrs(ctx, "could not queue integration refresh task after creating the integration",
			slog.Any("err", err),
			slog.String("integration_id", integration.ID.String()),
		)
		qfAttrs := slices.Concat(
			teltrace.UlidAttrs("integration.id", integration.ID),
			[]attribute.KeyValue{teltrace.EndeavorString("api.operation", "createIntegration")},
		)
		teltrace.AddSpanEvent(ctx, "api.integration_refresh.queue_failed", qfAttrs...)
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

func (s *Server) RetrieveIntegration(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.retrieveIntegration")
	defer func() { spanEnd("retrieved integration", err) }()

	// Parse integration ID from the URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("integration.id", id)...)

	out, herr := s.retrieveIntegration(ctx, c, id)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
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
}

func (s *Server) IntegrationCard(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.integrationCard")
	defer func() { spanEnd("rendered integration card", err) }()

	if id, err = ulid.Parse(c.Query("available_capabilities.integration")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("integration.id", id)...)

	out, herr := s.retrieveIntegration(ctx, c, id)
	if herr != nil {
		if herr.Err != nil {
			c.Error(herr.Err)
		}
		c.JSON(herr.Status, herr.Reply)
		return
	}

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

	data := scene.New(c).WithAPIData(out)
	data["SelectedTools"] = selectedTools
	data["AllToolsSelected"] = allToolsSelected

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/tools/partials/card.html",
		HTMLData: data,
	})
}

func (s *Server) retrieveIntegration(ctx context.Context, c *gin.Context, id ulid.ULID) (out *api.Integration, _ *errors.HTTPError) {
	var (
		err          error
		integration  *models.Integration
		cursor       *models.ULIDCursor
		promptPage   *models.MCPPromptPage
		resourcePage *models.MCPResourcePage
		toolPage     *models.MCPToolPage
	)

	// Fetch integration from the store.
	if integration, err = s.store.RetrieveIntegration(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return nil, &errors.HTTPError{
				Status: http.StatusNotFound,
				Reply:  api.Error("integration not found"),
			}
		}
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not retrieve integration"),
		}
	}

	// Create a new cursor for pagination requests with the default page size.
	// List store transactions for prompts, resources, and tools require a cursor to be provided.
	cursor = models.NewULIDCursor(ulid.Null, ulid.Null, pagination.DefaultPageSize)

	// Get the prompt, resource, and tool primitives for the integration.
	if promptPage, err = s.store.ListMCPPrompts(ctx, integration.ID, cursor); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not list integration prompts"),
		}
	}

	if resourcePage, err = s.store.ListMCPResources(c.Request.Context(), integration.ID, cursor); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not list integration resources"),
		}
	}

	if toolPage, err = s.store.ListMCPTools(c.Request.Context(), integration.ID, cursor); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not list integration tools"),
		}
	}

	// Set the prompts, resources, and tools on the integration model.
	integration.SetPrompts(promptPage.Prompts)
	integration.SetResources(resourcePage.Resources)
	integration.SetTools(toolPage.Tools)

	// Check for delete integration HTMX request.
	if modal := c.Query("modal"); modal != "" && modal == "delete" {
		s.DeleteModalView(c, "tool", integration.Name, "/v1/integrations/"+integration.ID.String())
		return nil, nil
	}

	// Convert integration to API type.
	if out, err = api.NewIntegrationDetail(integration); err != nil {
		return nil, &errors.HTTPError{
			Err:    err,
			Status: http.StatusInternalServerError,
			Reply:  api.Error("could not process integration data"),
		}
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
	ctx, span, spanEnd := newSpan(c, "api.updateIntegration")
	defer func() { spanEnd("updated integration", err) }()

	// Parse integration ID from URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("integration.id", id)...)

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
	if err = s.store.UpdateIntegration(ctx, integration); err != nil {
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
	ctx, span, spanEnd := newSpan(c, "api.deleteIntegration")
	defer func() { spanEnd("deleted integration", err) }()

	// Parse integration ID from URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("integration.id", id)...)

	// Delete integration from the store.
	if err = s.store.DeleteIntegration(ctx, id); err != nil {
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
	ctx, span, spanEnd := newSpan(c, "api.refreshIntegration")
	defer func() { spanEnd("refreshed integration", err) }()

	// Parse integration ID from the URL params.
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}
	span.SetAttributes(teltrace.UlidAttrs("integration.id", id)...)

	// Queue an integration refresh task
	if err = s.tasks.Queue(
		&mcp.IntegrationRefreshTask{
			Store:         s.store,
			IntegrationID: id,
		},
		radish.WithContext(teltrace.DetachContextForAsync(ctx)),
		radish.WithRetries(1),
		radish.WithBackOff(backoff.NewExponentialBackOff()),
	); err != nil {
		rlog.WarnAttrs(ctx, "could not queue integration refresh task manually",
			slog.Any("err", err),
			slog.String("integration_id", id.String()),
		)
		qfAttrs := slices.Concat(
			teltrace.UlidAttrs("integration.id", id),
			[]attribute.KeyValue{teltrace.EndeavorString("api.operation", "refreshIntegration")},
		)
		teltrace.AddSpanEvent(ctx, "api.integration_refresh.queue_failed", qfAttrs...)
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not refresh integration"))
		return
	}

	// HTMX clients delay reloading the detail partial (see tools/partials/single.html)
	// so the queued refresh task can run first; do not send integration-updated here.
	if htmx.IsHTMXRequest(c) {
		c.JSON(http.StatusNoContent, nil)
		return
	}

	c.JSON(http.StatusOK, nil)
}
