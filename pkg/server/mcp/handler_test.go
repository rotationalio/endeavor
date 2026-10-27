package mcp_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	mcpserver "go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
)

// Checks authentication, disabled transport behavior, and config route availability.
func TestStartMountsDisabledTransportAndAuthenticatedConfig(t *testing.T) {
	// TODO: PATCH config handler disabled until runtime configuration persistence is researched and planned
	t.Skip("PATCH config handler disabled until runtime configuration persistence is researched and planned")

	t.Cleanup(config.Reset)
	gin.SetMode(gin.TestMode)
	st, err := store.Open("mock:///")
	require.NoError(t, err)
	defer st.Close()
	cfg := conftest.Unmarked()
	cfg.MCP.Server = config.MCPServerConfig{}
	marked, err := cfg.Mark()
	require.NoError(t, err)
	require.NoError(t, config.Set(marked))
	require.NoError(t, mcpserver.Init(st))

	router := gin.New()
	auth := func(c *gin.Context) {
		if c.GetHeader("Authorization") != "Bearer qa-token" {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
	require.NoError(t, mcpserver.Start(router, auth))

	t.Run("config endpoint requires authentication", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPatch, "/mcp/config", strings.NewReader(`{"enabled":true}`))
		router.ServeHTTP(response, request)
		require.Equal(t, http.StatusUnauthorized, response.Code)
	})

	t.Run("disabled MCP transport returns not found", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		request.Header.Set("Authorization", "Bearer qa-token")
		router.ServeHTTP(response, request)
		require.Equal(t, http.StatusNotFound, response.Code)
	})

	t.Run("authenticated config patch enables the transport", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPatch, "/mcp/config", strings.NewReader(`{"enabled":true}`))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer qa-token")
		router.ServeHTTP(response, request)
		require.Equal(t, http.StatusOK, response.Code)
	})

	t.Run("invalid config patch does not change runtime settings", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPatch, "/mcp/config", strings.NewReader(`{"enabled":false,"include":["unknown"]}`))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer qa-token")
		router.ServeHTTP(response, request)
		require.Equal(t, http.StatusBadRequest, response.Code)
	})

	t.Run("enabled MCP transport forwards requests to the SDK", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/mcp", nil)
		request.Header.Set("Authorization", "Bearer qa-token")
		router.ServeHTTP(response, request)
		require.NotEqual(t, http.StatusNotFound, response.Code)
	})
}
