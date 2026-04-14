package callbacks_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/oauth/client/callbacks"
)

// Tests for [callbacks.RedirectHandler]: query parsing, status codes, and redirect Location
// without Endeavor-specific MCP wiring.

// TestRedirectHandler_deliverError_returns400 ensures protocol errors from Deliver surface as 400.
func TestRedirectHandler_deliverError_returns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/cb", callbacks.RedirectHandler(callbacks.RedirectHandlerOptions{
		Deliver: func(c *gin.Context, state, code, stateQuery, oauthErr string) (callbacks.ContextKey, bool, error) {
			return "", false, errors.New("deliver failed")
		},
	}))

	req := httptest.NewRequest(http.MethodGet, "/cb?state=s&code=c", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, callbacks.PublicDeliverErrorBody, w.Body.String())
	require.NotContains(t, w.Body.String(), "deliver failed")
}

// TestRedirectHandler_successRedirects applies See Other to [RedirectHandlerOptions.RedirectURL].
func TestRedirectHandler_successRedirects(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/cb", callbacks.RedirectHandler(callbacks.RedirectHandlerOptions{
		Deliver: func(c *gin.Context, state, code, stateQuery, oauthErr string) (callbacks.ContextKey, bool, error) {
			require.Equal(t, "st", state)
			require.Equal(t, "cd", code)
			return "opaque-ctx-1", true, nil
		},
		RedirectURL: func(contextKey callbacks.ContextKey) string {
			return "/tools/" + string(contextKey) + "?ok=1"
		},
	}))

	req := httptest.NewRequest(http.MethodGet, "/cb?state=st&code=cd", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusSeeOther, w.Code)
	require.Equal(t, "/tools/opaque-ctx-1?ok=1", w.Header().Get("Location"))
}

// TestRedirectHandler_incompleteReturns200PlainText covers Deliver (success=false, err=nil) (IdP error already handled).
func TestRedirectHandler_incompleteReturns200PlainText(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/cb", callbacks.RedirectHandler(callbacks.RedirectHandlerOptions{
		Deliver: func(c *gin.Context, state, code, stateQuery, oauthErr string) (callbacks.ContextKey, bool, error) {
			return "", false, nil
		},
		IncompleteMessage: "done but incomplete",
	}))

	req := httptest.NewRequest(http.MethodGet, "/cb?error=access_denied", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "done but incomplete", w.Body.String())
}

// TestRedirectHandler_successEmptyContextKey_returns500 ensures success=true with empty contextKey is rejected.
func TestRedirectHandler_successEmptyContextKey_returns500(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/cb", callbacks.RedirectHandler(callbacks.RedirectHandlerOptions{
		Deliver: func(c *gin.Context, state, code, stateQuery, oauthErr string) (callbacks.ContextKey, bool, error) {
			return "", true, nil
		},
	}))

	req := httptest.NewRequest(http.MethodGet, "/cb?state=st&code=cd", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)
}
