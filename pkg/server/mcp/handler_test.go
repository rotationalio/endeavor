package mcp_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/server/mcp"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
	"go.rtnl.ai/ulid"
)

// Checks that authenticated claims and the access token reach the MCP request context.
func TestClaimsContextMiddlewareCopiesAuthenticatedClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)
	claims := &auth.Claims{}
	claims.SetSubjectID(auth.SubjectUser, ulid.Make())

	router := gin.New()
	authentication := func(c *gin.Context) {
		gimlet.Set(c, gimlet.KeyUserClaims, claims)
		gimlet.Set(c, gimlet.KeyAccessToken, "test-token")
		c.Next()
	}
	router.GET("/claims", authentication, mcp.ClaimsContextMiddlewareForTest(), func(c *gin.Context) {
		value, ok := gimlet.Get(c.Request.Context(), gimlet.KeyUserClaims)
		require.True(t, ok)
		require.Same(t, claims, value)
		token, ok := gimlet.Get(c.Request.Context(), gimlet.KeyAccessToken)
		require.True(t, ok)
		require.Equal(t, "test-token", token)
		c.Status(http.StatusNoContent)
	})

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/claims", nil))
	require.Equal(t, http.StatusNoContent, response.Code)
}

// Checks that requests without claims are rejected before reaching the SDK handler.
func TestClaimsContextMiddlewareRejectsMissingClaims(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/claims", mcp.ClaimsContextMiddlewareForTest(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/claims", nil))
	require.Equal(t, http.StatusUnauthorized, response.Code)
}

// Checks that disabled startup mounts no MCP routes, including the removed config route.
func TestStartMountsDisabledTransportWithoutConfigRoute(t *testing.T) {
	// Start a fresh MCP package with the transport disabled.
	mcp.ResetForTest(t)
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
	require.NoError(t, mcp.Init(mcp.Dependencies{Store: st}))

	// Mount the routes and verify the transport remains absent.
	router := gin.New()
	authentication := func(c *gin.Context) {
		claims := &auth.Claims{}
		claims.SetSubjectID(auth.SubjectUser, ulid.Make())
		gimlet.Set(c, gimlet.KeyUserClaims, claims)
		c.Next()
	}
	require.NoError(t, mcp.Start(router, &quarterdeck.Quarterdeck{}, authentication))

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/mcp", nil))
	require.Equal(t, http.StatusNotFound, response.Code)
}

// Invoke an MCP tool from an HTTP request.
func TestToolHandler(t *testing.T) {
	mcp.ResetForTest(t)
	t.Cleanup(config.Reset)
	gin.SetMode(gin.TestMode)
	st, err := store.Open("mock:///")
	require.NoError(t, err)
	defer st.Close()
	cfg := conftest.Unmarked()
	cfg.MCP.Server = config.MCPServerConfig{Enabled: true, AllowWrites: true}
	marked, err := cfg.Mark()
	require.NoError(t, err)
	require.NoError(t, config.Set(marked))
	require.NoError(t, mcp.Init(mcp.Dependencies{Store: st}))

	router := gin.New()
	authentication := func(c *gin.Context) {
		claims := &auth.Claims{}
		claims.SetSubjectID(auth.SubjectUser, ulid.Make())
		gimlet.Set(c, gimlet.KeyUserClaims, claims)
		c.Next()
	}
	require.NoError(t, mcp.Start(router, &quarterdeck.Quarterdeck{}, authentication))

	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name": "create_agent",
			"arguments": tools.ToolCallInput{
				Tool:  "create_agent",
				Input: json.RawMessage(`{"name":"test","description":"test"}`),
			},
		},
	}
	data, err := json.Marshal(payload)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBuffer(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	require.Equal(t, http.StatusOK, response.Code)
}
