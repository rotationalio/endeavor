package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generic OAuth Callback
//=============================================================================

// A successful callback completes the saved OAuth flow, passes its integration
// owner to the success hook, and redirects to the requested local page.
func TestOAuthCallbackHandlerCompletesDurableFlow(t *testing.T) {
	// Set up a manager that records callback input and returns an integration owner.
	gin.SetMode(gin.TestMode)
	owner := oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: ulid.MakeSecure()}
	manager := &testOAuthManager{completeOwner: owner}
	var completedOwner oauth.Owner
	handler := NewOAuthCallbackHandler(OAuthCallbackOptions{
		Manager:  manager,
		FlowKind: oauth.FlowKindCode,
		DefaultTarget: func(oauth.Owner) string {
			return "/tools"
		},
		OnSuccess: func(_ context.Context, received oauth.Owner) error {
			completedOwner = received
			return nil
		},
	})
	request := httptest.NewRequest(http.MethodGet, "/v2/oauth/callback?state=state-1&code=code-1&iss=https://issuer.example.com&return_target=/tools/next", nil)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request

	// Handle the browser callback.
	handler(context)

	// Assert that only callback data reached the manager and the local target was used.
	require.Equal(t, http.StatusSeeOther, recorder.Code)
	require.Equal(t, "/tools/next", recorder.Header().Get("Location"))
	require.Equal(t, "state-1", manager.callback.State)
	require.Equal(t, "code-1", manager.callback.Code)
	require.Equal(t, "https://issuer.example.com", manager.callback.Issuer)
	require.Equal(t, owner, completedOwner)
}

// An unsupported OAuth flow returns 501 without attempting to complete a flow.
func TestOAuthCallbackHandlerRejectsUnsupportedFlow(t *testing.T) {
	// Set up a manager that would fail the test if callback completion occurred.
	gin.SetMode(gin.TestMode)
	manager := &testOAuthManager{}
	handler := NewOAuthCallbackHandler(OAuthCallbackOptions{
		Manager:  manager,
		FlowKind: oauth.FlowKind("unsupported"),
	})
	request := httptest.NewRequest(http.MethodGet, "/v2/oauth/callback?state=state-1", nil)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request

	// Handle the unsupported callback.
	handler(context)

	// Assert that the response is safe and no durable completion was attempted.
	require.Equal(t, http.StatusNotImplemented, recorder.Code)
	require.Empty(t, manager.callback.State)
}

// Callback redirects keep local application paths and reject external targets.
func TestSafeReturnTargetRejectsExternalDestinations(t *testing.T) {
	// Set up the default in-application destination.
	fallback := "/tools"

	// Assert that valid local paths are preserved and unsafe targets fall back.
	require.Equal(t, "/tools/next", safeReturnTarget("/tools/next", fallback))
	require.Equal(t, fallback, safeReturnTarget("https://attacker.example.com", fallback))
	require.Equal(t, fallback, safeReturnTarget("//attacker.example.com", fallback))
	require.Equal(t, fallback, safeReturnTarget("", fallback))
}

// Known OAuth failures become actionable API errors; unexpected failures use a
// generic message instead of exposing provider or credential details.
func TestOAuthHTTPErrorMapsAndRedactsFailures(t *testing.T) {
	// Map a recoverable authorization failure.
	actionable := oauthHTTPError(
		fmt.Errorf("refresh token: %w", errors.ErrOAuthTokenRequired),
		"could not load OAuth authorization status",
	)

	// Assert that the response directs the caller to authorize again.
	require.Equal(t, http.StatusUnauthorized, actionable.Status)
	require.Equal(t, "authorization_required", actionable.Reply.(api.Reply).Error)

	// Map an unexpected provider failure containing sensitive operational details.
	internal := oauthHTTPError(errors.New("provider returned credential=secret-value"), "could not start OAuth authorization")

	// Assert that the public reply retains only the generic fallback.
	require.Equal(t, http.StatusInternalServerError, internal.Status)
	require.Equal(t, "could not start OAuth authorization", internal.Reply.(api.Reply).Error)
	require.NotContains(t, internal.Reply.(api.Reply).Error, "secret-value")
}

// OAuth begin uses the integration endpoint as the resource and returns the
// flow details supplied by the durable OAuth manager.
func TestOAuthBeginUsesIntegrationResourceAndGenericManager(t *testing.T) {
	// Set up a server with a mocked integration lookup and durable flow manager.
	gin.SetMode(gin.TestMode)
	integrationID := ulid.MakeSecure()
	integration := &models.Integration{}
	integration.ID = integrationID
	integration.Endpoint.String = "https://mcp.example.com"
	integration.Endpoint.Valid = true
	manager := &testOAuthManager{
		authorization: oauth.Authorization{
			FlowID: "flow-1",
			URL:    "https://issuer.example.com/authorize",
		},
	}
	server := newOAuthHandlerServer(t, integration, manager)
	input := api.OAuthBeginInput{
		Owner: api.OAuthOwner{
			Kind: oauth.OwnerKindIntegration,
			ID:   integrationID,
		},
		Scopes:       []string{"tools.read"},
		ReturnTarget: "/tools/" + integrationID.String(),
	}
	body, err := json.Marshal(input)
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/v2/oauth/begin", bytes.NewReader(body))
	context.Request.Header.Set("Content-Type", "application/json")

	// Begin the durable authorization flow.
	herr := server.OAuthBegin(context.Request.Context(), context)
	require.Nil(t, herr)

	// Assert that the manager receives the integration owner and endpoint resource.
	require.Equal(t, oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: integrationID}, manager.beginOwner)
	require.Equal(t, "https://mcp.example.com", manager.beginOptions.Resource)
	require.Equal(t, server.conf.Origin+mcp.OAuthCallbackPath+"?return_target=%2Ftools%2F"+integrationID.String(), manager.beginOptions.RedirectURL)
	require.Equal(t, []string{"tools.read"}, manager.beginOptions.Scopes)
	var output api.OAuthBeginOutput
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &output))
	require.Equal(t, manager.authorization.FlowID, output.FlowID)
	require.Equal(t, manager.authorization.URL, output.AuthorizationURL)
}

// OAuth status returns public flow state while hiding provider error details
// and credential material.
func TestOAuthStatusReturnsPublicFlowState(t *testing.T) {
	// Set up an integration owner and a manager response containing an internal error.
	gin.SetMode(gin.TestMode)
	integrationID := ulid.MakeSecure()
	integration := &models.Integration{}
	integration.ID = integrationID
	manager := &testOAuthManager{
		status: oauth.FlowStatusResponse{
			Status: oauth.FlowSucceeded,
			Error:  "provider token exchange details",
		},
	}
	server := newOAuthHandlerServer(t, integration, manager)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(
		http.MethodGet,
		"/v2/oauth/status?owner_kind=integration&owner_id="+integrationID.String()+"&flow_id=flow-1",
		nil,
	)

	// Read the durable flow status.
	herr := server.OAuthStatus(context.Request.Context(), context)
	require.Nil(t, herr)

	// Assert that the public reply redacts the underlying failure detail.
	var output api.OAuthStatusOutput
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &output))
	require.Equal(t, oauth.FlowSucceeded, output.Status)
	require.Equal(t, "authorization failed", output.Error)
	require.NotContains(t, recorder.Body.String(), "provider token exchange details")
}

// OAuth cancel validates the integration owner, then forwards the owner and
// flow ID to the generic durable-flow manager.
func TestOAuthCancelDelegatesOwnerScopedFlow(t *testing.T) {
	// Set up a retrievable integration owner and manager.
	gin.SetMode(gin.TestMode)
	integrationID := ulid.MakeSecure()
	integration := &models.Integration{}
	integration.ID = integrationID
	manager := &testOAuthManager{}
	server := newOAuthHandlerServer(t, integration, manager)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(
		http.MethodPost,
		"/v2/oauth/cancel?ownerKind=integration&ownerId="+integrationID.String()+"&flowId=flow-1",
		nil,
	)

	// Cancel the durable authorization flow.
	herr := server.OAuthCancel(context.Request.Context(), context)
	require.Nil(t, herr)

	// Assert that cancellation is constrained to the integration owner and flow ID.
	require.Equal(t, oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: integrationID}, manager.cancelOwner)
	require.Equal(t, "flow-1", manager.cancelFlowID)
	var output map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &output))
	require.Equal(t, true, output["cancelled"])
	require.Equal(t, "flow-1", output["flowId"])
}

//=============================================================================
// OAuth Manager Double
//=============================================================================

// testOAuthManager records handler calls without making OAuth network requests.
type testOAuthManager struct {
	authorization oauth.Authorization
	beginOwner    oauth.Owner
	beginOptions  oauth.AuthorizationOptions
	callback      oauth.Callback
	completeOwner oauth.Owner
	completeErr   error
	status        oauth.FlowStatusResponse
	cancelOwner   oauth.Owner
	cancelFlowID  string
	cancelErr     error
}

// BeginAuthCode records the requested owner and authorization options.
func (m *testOAuthManager) BeginAuthCode(_ context.Context, owner oauth.Owner, options oauth.AuthorizationOptions) (oauth.Authorization, error) {
	m.beginOwner = owner
	m.beginOptions = options
	return m.authorization, nil
}

// CompleteAuthCode records callback parameters and returns the configured owner.
func (m *testOAuthManager) CompleteAuthCode(_ context.Context, callback oauth.Callback) (oauth.Owner, error) {
	m.callback = callback
	return m.completeOwner, m.completeErr
}

// Cancel records the owner and flow ID being cancelled.
func (m *testOAuthManager) Cancel(_ context.Context, owner oauth.Owner, flowID string) error {
	m.cancelOwner = owner
	m.cancelFlowID = flowID
	return m.cancelErr
}

// Status returns the configured public flow state used by handler tests.
func (m *testOAuthManager) Status(context.Context, oauth.Owner, string) (oauth.FlowStatusResponse, error) {
	return m.status, nil
}

//=============================================================================
// OAuth Handler Setup
//=============================================================================

// newOAuthHandlerServer creates a minimal server with one mock integration.
func newOAuthHandlerServer(t *testing.T, integration *models.Integration, manager OAuthManager) *Server {
	t.Helper()
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })
	backend.OnRetrieveIntegration = func(id ulid.ULID) (*models.Integration, error) {
		if integration != nil && integration.ID == id {
			return integration, nil
		}
		return nil, errors.New("integration not found")
	}
	return &Server{
		conf:  config.Config{Origin: "https://endeavor.example.com"},
		store: st,
		oauth: manager,
	}
}
