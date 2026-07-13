package server

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// PostIntegrationOAuthBegin starts a background MCP connect with browser OAuth
// for this integration. This is called by the workspace/tools/oauth.html template.
func (s *Server) PostIntegrationOAuthBegin(c *gin.Context) {
	ctx, span, spanEnd := newSpan(c, "api.integrationOAuthBegin")
	var err error
	defer func() { spanEnd("integration oauth begin", err) }()

	// Parse the integration ID from the URL params.
	id, err := ulid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration id is required"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Integration, id))

	// Verify the integration exists.
	if _, err = s.storev2.RetrieveIntegration(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("integration not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, api.Error("could not verify integration"))
		return
	}

	if _, ok := mcp.SnapshotGateway(); !ok {
		err = mcp.ErrMCPShutdown
		c.JSON(http.StatusInternalServerError, api.Error("mcp gateway is not available"))
		return
	}

	// Begin the OAuth connect job (a goroutine is started in the background).
	if err = mcp.BeginIntegrationOAuthConnect(ctx, id); err != nil {
		// If the error is that the OAuth connect is already in progress, return a 409.
		if errors.Is(err, mcp.ErrOAuthConnectBusy) {
			c.JSON(http.StatusConflict, api.Error("An OAuth sign-in flow is already in progress for this integration."))
			return
		}

		// Another error, log and return a 500.
		rlog.ErrorAttrs(c.Request.Context(), "integration oauth begin failed",
			slog.Any("err", err),
			slog.String("integration_id", id.String()),
		)
		c.JSON(http.StatusInternalServerError, api.Error("Could not start OAuth sign-in. Try again later."))
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"started": true})
}

// PostIntegrationOAuthCancel aborts an in-flight browser OAuth connect for this integration
// so the client can call begin again (for example after closing the tab or getting HTTP 409).
func (s *Server) PostIntegrationOAuthCancel(c *gin.Context) {
	ctx, span, spanEnd := newSpan(c, "api.integrationOAuthCancel")
	defer func() { spanEnd("integration oauth cancel", nil) }()

	id, err := ulid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration id is required"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Integration, id))

	if _, err := s.storev2.RetrieveIntegration(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("integration not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, api.Error("could not verify integration"))
		return
	}

	if _, ok := mcp.SnapshotGateway(); !ok {
		c.JSON(http.StatusInternalServerError, api.Error("mcp gateway is not available"))
		return
	}

	cancelled := mcp.CancelIntegrationOAuthConnect(id)
	c.JSON(http.StatusOK, gin.H{"cancelled": cancelled})
}

// GetIntegrationOAuthStatus returns phase + authorization_url for the active
// connect job (if any). This is called by the workspace/tools/oauth.html template.
func (s *Server) GetIntegrationOAuthStatus(c *gin.Context) {
	ctx, span, spanEnd := newSpan(c, "api.integrationOAuthStatus")
	defer func() { spanEnd("integration oauth status", nil) }()

	// Parse the integration ID from the URL params.
	id, err := ulid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration id is required"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Integration, id))

	// Verify the integration exists.
	if _, err := s.storev2.RetrieveIntegration(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("integration not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, api.Error("could not verify integration"))
		return
	}

	// Return the status of the OAuth connect job.
	st := mcp.IntegrationOAuthConnectStatus(ctx, id)
	c.JSON(http.StatusOK, st)
}
