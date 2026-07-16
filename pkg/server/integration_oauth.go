package server

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/x/rlog"
)

// PostIntegrationOAuthBegin starts a background MCP connect with browser OAuth
// for this integration. This is called by the workspace/tools/oauth.html template.
func (s *Server) PostIntegrationOAuthBegin(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var err error

	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	if _, err = s.store.RetrieveIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	if _, ok := mcp.SnapshotGateway(); !ok {
		err = mcp.ErrMCPShutdown
		return api.Error(http.StatusInternalServerError, err, "mcp gateway is not available")
	}

	if err = mcp.BeginIntegrationOAuthConnect(ctx, id); err != nil {
		// If the error is that the OAuth connect is already in progress, return a 409.
		if errors.Is(err, mcp.ErrOAuthConnectBusy) {
			return api.Error(http.StatusConflict, err, "An OAuth sign-in flow is already in progress for this integration.")
		}

		rlog.ErrorAttrs(c.Request.Context(), "integration oauth begin failed",
			slog.Any("err", err),
			slog.String("integration_id", id.String()),
		)
		return api.Error(http.StatusInternalServerError, err, "Could not start OAuth sign-in. Try again later.")
	}

	c.JSON(http.StatusAccepted, gin.H{"started": true})
	return nil
}

// PostIntegrationOAuthCancel aborts an in-flight browser OAuth connect for this integration
// so the client can call begin again (for example after closing the tab or getting HTTP 409).
func (s *Server) PostIntegrationOAuthCancel(ctx context.Context, c *gin.Context) *errors.HTTPError {
	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	if _, err := s.store.RetrieveIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	if _, ok := mcp.SnapshotGateway(); !ok {
		return api.Error(http.StatusInternalServerError, mcp.ErrMCPShutdown, "mcp gateway is not available")
	}

	cancelled := mcp.CancelIntegrationOAuthConnect(id)
	c.JSON(http.StatusOK, gin.H{"cancelled": cancelled})
	return nil
}

// GetIntegrationOAuthStatus returns phase + authorization_url for the active
// connect job (if any). This is called by the workspace/tools/oauth.html template.
func (s *Server) GetIntegrationOAuthStatus(ctx context.Context, c *gin.Context) *errors.HTTPError {
	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	if _, err := s.store.RetrieveIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	st := mcp.IntegrationOAuthConnectStatus(ctx, id)
	c.JSON(http.StatusOK, st)
	return nil
}
