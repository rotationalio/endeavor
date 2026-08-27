package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generic OAuth Callback
//=============================================================================

// A successful callback completes the saved OAuth flow, passes its integration
// owner to the success hook, and redirects to the backend-owned page.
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

	// Assert that only callback data reached the manager and the fixed target was used.
	require.Equal(t, http.StatusSeeOther, recorder.Code)
	require.Equal(t, "/tools", recorder.Header().Get("Location"))
	require.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
	require.Equal(t, "no-referrer", recorder.Header().Get("Referrer-Policy"))
	require.Equal(t, "state-1", manager.callback.State)
	require.Equal(t, "code-1", manager.callback.Code)
	require.Equal(t, "https://issuer.example.com", manager.callback.Issuer)
	require.Equal(t, owner, completedOwner)
}

// Verifies that a failure in the post-completion refresh hook does not turn a
// consumed authorization code into a retryable browser error.
func TestOAuthCallbackHandlerRedirectsAfterPostCompletionFailure(t *testing.T) {
	// Return a completed owner from the manager while forcing the asynchronous
	// follow-up hook to fail.
	gin.SetMode(gin.TestMode)
	owner := oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: ulid.MakeSecure()}
	manager := &testOAuthManager{completeOwner: owner}
	handler := NewOAuthCallbackHandler(OAuthCallbackOptions{
		Manager:       manager,
		FlowKind:      oauth.FlowKindCode,
		DefaultTarget: func(oauth.Owner) string { return "/tools" },
		OnSuccess: func(context.Context, oauth.Owner) error {
			return errors.New("queue unavailable")
		},
	})
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(
		http.MethodGet,
		"/v2/oauth/callback?state=state-1&code=code-1",
		nil,
	)

	// Process the otherwise successful callback.
	handler(context)

	// Completion still redirects to the backend-owned tools page and the code
	// was consumed exactly once.
	require.Equal(t, http.StatusSeeOther, recorder.Code)
	require.Equal(t, "/tools", recorder.Header().Get("Location"))
	require.Equal(t, "state-1", manager.callback.State)
}

// Verifies that a callback with state but neither code nor provider error is
// rejected before the durable flow can be claimed.
func TestOAuthCallbackHandlerRejectsMissingCodeBeforeClaim(t *testing.T) {
	// Build a code-flow callback handler with a manager that records claims.
	gin.SetMode(gin.TestMode)
	manager := &testOAuthManager{}
	handler := NewOAuthCallbackHandler(OAuthCallbackOptions{
		Manager:  manager,
		FlowKind: oauth.FlowKindCode,
	})
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(
		http.MethodGet,
		"/v2/oauth/callback?state=state-1",
		nil,
	)

	// Process the malformed callback.
	handler(context)

	// The response is safe and no callback data reached the manager.
	require.Equal(t, http.StatusBadRequest, recorder.Code)
	require.Empty(t, manager.callback.State)
	require.NotContains(t, recorder.Body.String(), "code")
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

// OAuth client configuration failures are returned as inline-friendly errors
// rather than the generic OAuth 500 response.
func TestOAuthConfigurationHTTPErrorIsActionable(t *testing.T) {
	mapped := oauthConfigurationHTTPError(
		fmt.Errorf("probe failed: %w", mcp.ErrOAuthMetadataMissing),
	)

	require.Equal(t, http.StatusUnprocessableEntity, mapped.Status)
	require.Equal(t, "oauth_configuration_invalid", mapped.Reply.(api.Reply).Error)
	require.NotContains(t, mapped.Reply.(api.Reply).Error, "probe failed")
}

// OAuth begin uses the persisted canonical resource and returns the flow
// details supplied by the durable OAuth manager.
func TestOAuthBeginUsesIntegrationResourceAndGenericManager(t *testing.T) {
	// Set up a server with a mocked integration lookup and durable flow manager.
	gin.SetMode(gin.TestMode)
	integrationID := ulid.MakeSecure()
	integration := &models.Integration{}
	integration.ID = integrationID
	integration.Endpoint.String = "https://mcp.example.com"
	integration.Endpoint.Valid = true
	manager := &testOAuthManager{
		grantResource: "https://canonical.example/resource",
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

	// Assert that the manager receives the integration owner and canonical resource.
	require.Equal(t, oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: integrationID}, manager.beginOwner)
	require.Equal(t, "https://canonical.example/resource", manager.beginOptions.Resource)
	require.Equal(t, server.conf.Origin+mcp.OAuthCallbackPath, manager.beginOptions.RedirectURL)
	require.Empty(t, manager.beginOptions.Scopes)
	require.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
	require.Equal(t, "no-referrer", recorder.Header().Get("Referrer-Policy"))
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
			Status:    oauth.FlowFailed,
			ErrorCode: "code_exchange_failed",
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
	require.Equal(t, oauth.FlowFailed, output.Status)
	require.Equal(t, "code_exchange_failed", output.ErrorCode)
	require.Equal(t, "no-store", recorder.Header().Get("Cache-Control"))
	require.Equal(t, "no-referrer", recorder.Header().Get("Referrer-Policy"))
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

// Verifies that a recent persisted refresh timestamp suppresses duplicate
// manual refresh enqueueing during the cooldown window.
func TestRefreshIntegrationSkipsRecentRefresh(t *testing.T) {
	// Seed an integration whose catalog was refreshed just before this request.
	gin.SetMode(gin.TestMode)
	integration := &models.Integration{}
	integration.ID = ulid.MakeSecure()
	integration.LastRefresh = fields.Time(time.Now())
	server := newOAuthHandlerServer(t, integration, &testOAuthManager{})
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Params = gin.Params{{Key: "id", Value: integration.ID.String()}}
	context.Request = httptest.NewRequest(
		http.MethodPost,
		"/v2/integrations/"+integration.ID.String()+"/refresh",
		nil,
	)

	// Request another manual refresh within the cooldown.
	herr := server.RefreshIntegration(context.Request.Context(), context)

	// The request succeeds without requiring a queue or changing state. No
	// queue was initialized, so if the refresh was not skipped, then an error
	// would be returned.
	require.Nil(t, herr)
	require.Equal(t, http.StatusOK, recorder.Code)
}

//=============================================================================
// OAuth Manager Double
//=============================================================================

// testOAuthManager records handler calls without making OAuth network requests.
type testOAuthManager struct {
	authorization oauth.Authorization
	beginOwner    oauth.Owner
	beginOptions  oauth.AuthorizationOptions
	grantResource string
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

// Satisfies configuration calls without adding network behavior to handler
// tests.
func (m *testOAuthManager) Configure(context.Context, oauth.Owner, oauth.ClientConfig) error {
	return nil
}

func (m *testOAuthManager) Configured(context.Context, oauth.Owner) (bool, error) {
	return true, nil
}

func (m *testOAuthManager) GrantResource(context.Context, oauth.Owner) (string, error) {
	if m.grantResource != "" {
		return m.grantResource, nil
	}
	return "https://mcp.example.com", nil
}

func (m *testOAuthManager) Deauthorize(context.Context, oauth.Owner) error {
	return nil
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
