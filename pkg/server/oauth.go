package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/errors"
	horizontypes "go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/mcp/refresh"
	"go.rtnl.ai/endeavor/pkg/oauth"
	oauthtypes "go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=============================
// OAuth API handlers
//=============================

// OAuthManager provides the durable OAuth operations used by HTTP handlers.
// The server depends on this narrow behavior instead of a concrete flow manager.
type OAuthManager interface {
	BeginAuthCode(context.Context, oauth.Owner, oauth.AuthorizationOptions) (oauth.Authorization, error)
	CompleteAuthCode(context.Context, oauth.Callback) (oauth.Owner, error)
	Cancel(context.Context, oauth.Owner, string) error
	Status(context.Context, oauth.Owner, string) (oauth.FlowStatusResponse, error)
	Configure(context.Context, oauth.Owner, oauth.ClientConfig) error
	Configured(context.Context, oauth.Owner) (bool, error)
	GrantResource(context.Context, oauth.Owner) (string, error)
	Deauthorize(context.Context, oauth.Owner) error
}

// Holds the variables needed to render an OAuth flow status.
type oauthFlowTemplateData struct {
	IntegrationID    ulid.ULID
	FlowID           string
	AuthorizationURL string
	Status           oauth.FlowStatus
	ErrorCode        string
	ExpiresAt        time.Time
}

// Holds the integration id for the Authentication needed button.
type initializeOauthTemplateData struct {
	ID ulid.ULID
}

// oauthQuietReset is true when cancel or expiry should bring back the
// Authentication needed button instead of showing an error.
func oauthQuietReset(status oauth.FlowStatus, errorCode string) bool {
	return status == oauth.FlowCanceled || errorCode == "authorization_expired"
}

// oauthAuthorizationReadyTrigger asks the detail page to point the Connecting
// popup at the provider authorize URL after the HTMX swap finishes.
func oauthAuthorizationReadyTrigger(integrationID ulid.ULID, authorizationURL string) string {
	payload, err := json.Marshal(map[string]any{
		"oauth-authorization-ready": map[string]string{
			"integrationId": integrationID.String(),
			"url":           authorizationURL,
		},
	})
	if err != nil {
		return ""
	}
	return string(payload)
}

// OAuthConnectingPage is the short holding page shown in the popup while the
// server creates the authorization URL.
func (s *Server) OAuthConnectingPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.oauthConnectingPage")
	defer func() { spanEnd("rendered oauth connecting page", nil) }()

	c.HTML(http.StatusOK, "auth/oauth/connecting.html", scene.New(c))
}

// Removes the current integration authorization and leaves the configured OAuth
// client ready for a new authorization flow.
func (s *Server) OAuthReauthorize(ctx context.Context, c *gin.Context) *errors.HTTPError {
	if s.oauth == nil {
		return api.Error(http.StatusServiceUnavailable, mcp.ErrOAuthUnavailable, "oauth is unavailable")
	}

	id, herr := ParseULID(c, "id")
	if herr != nil {
		return herr
	}

	if _, err := s.store.RetrieveIntegration(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	if err := s.oauth.Deauthorize(ctx, oauth.Owner{Kind: oauth.OwnerKindIntegration, ID: id}); err != nil {
		return oauthHTTPError(err, "could not reauthorize integration")
	}

	if err := s.store.UpdateIntegrationStatus(ctx, id, horizontypes.StatusAuthRequired); err != nil {
		return s.ReplyStoreError(err, resource.Integration)
	}

	htmx.TriggerUpdateEvent(c, resource.Integration)
	c.Status(http.StatusNoContent)
	return nil
}

// Starts a durable, owner-scoped authorization flow from backend integration
// state.
func (s *Server) OAuthBegin(ctx context.Context, c *gin.Context) *errors.HTTPError {
	setOAuthResponseHeaders(c)
	if s.oauth == nil {
		return api.Error(http.StatusServiceUnavailable, mcp.ErrOAuthUnavailable, "oauth is unavailable")
	}

	input := &api.OAuthBeginInput{}
	if err := c.ShouldBindJSON(input); err != nil && !errors.Is(err, io.EOF) {
		return api.Error(http.StatusBadRequest, err, "could not parse OAuth begin request")
	}

	owner, err := oauthOwnerFromAPI(ctx, s, input.Owner)
	if err != nil {
		return err
	}

	resourceURL, resourceErr := s.oauth.GrantResource(ctx, oauth.Owner{
		Kind: oauth.OwnerKindIntegration,
		ID:   owner.ID,
	})
	if resourceErr != nil {
		return oauthHTTPError(resourceErr, "could not load OAuth configuration")
	}
	resourceURL = strings.TrimSpace(resourceURL)
	if resourceURL == "" {
		return api.Error(http.StatusBadRequest, errors.New("resource is required"), "resource is required")
	}

	redirectURL := s.conf.Origin + mcp.OAuthCallbackPath

	authorization, oauthErr := s.oauth.BeginAuthCode(ctx, oauth.Owner{
		Kind: oauth.OwnerKindIntegration,
		ID:   owner.ID,
	}, oauth.AuthorizationOptions{
		Resource:    resourceURL,
		RedirectURL: redirectURL,
	})
	if oauthErr != nil {
		return oauthHTTPError(oauthErr, "could not start OAuth authorization")
	}

	if htmx.IsHTMXRequest(c) {
		c.Header(htmx.HXTriggerAfterSettle, oauthAuthorizationReadyTrigger(owner.ID, authorization.URL))
		c.HTML(http.StatusOK, "workspace/tools/components/oauth_status.html", oauthFlowTemplateData{
			IntegrationID:    owner.ID,
			FlowID:           authorization.FlowID,
			AuthorizationURL: authorization.URL,
			Status:           oauth.FlowAwaiting,
		})
		return nil
	}

	c.JSON(http.StatusOK, &api.OAuthBeginOutput{
		FlowID:           authorization.FlowID,
		AuthorizationURL: authorization.URL,
	})
	return nil
}

// OAuthCancel cancels one durable flow for its owner.
func (s *Server) OAuthCancel(ctx context.Context, c *gin.Context) *errors.HTTPError {
	setOAuthResponseHeaders(c)
	if s.oauth == nil {
		return api.Error(http.StatusServiceUnavailable, mcp.ErrOAuthUnavailable, "oauth is unavailable")
	}

	owner, herr := s.oauthOwnerFromQuery(ctx, c)
	if herr != nil {
		return herr
	}

	flowID, err := flowIDFromRequest(c)
	if err != nil {
		return api.Error(http.StatusBadRequest, err, "flowId is required")
	}

	if err := s.oauth.Cancel(ctx, owner, flowID); err != nil {
		return oauthHTTPError(err, "could not cancel OAuth authorization")
	}

	if htmx.IsHTMXRequest(c) {
		// Show Authentication needed again so the user can retry when ready.
		c.HTML(http.StatusOK, "workspace/tools/components/initialize_oauth.html", initializeOauthTemplateData{
			ID: owner.ID,
		})
		return nil
	}

	c.JSON(http.StatusOK, gin.H{"cancelled": true, "flowId": flowID})
	return nil
}

// OAuthStatus returns only public durable-flow state.
func (s *Server) OAuthStatus(ctx context.Context, c *gin.Context) *errors.HTTPError {
	setOAuthResponseHeaders(c)
	if s.oauth == nil {
		return api.Error(http.StatusServiceUnavailable, mcp.ErrOAuthUnavailable, "oauth is unavailable")
	}

	owner, herr := s.oauthOwnerFromQuery(ctx, c)
	if herr != nil {
		return herr
	}

	flowID, err := flowIDFromRequest(c)
	if err != nil {
		return api.Error(http.StatusBadRequest, err, "flowId is required")
	}

	status, err := s.oauth.Status(ctx, owner, flowID)
	if err != nil {
		return oauthHTTPError(err, "could not load OAuth authorization status")
	}

	if htmx.IsHTMXRequest(c) {
		if oauthQuietReset(status.Status, status.ErrorCode) {
			// Swap the whole flow region back to Authentication needed.
			c.Header(htmx.HXRetarget, "#integration-oauth-flow-"+owner.ID.String())
			c.Header(htmx.HXReswap, "outerHTML")
			c.HTML(http.StatusOK, "workspace/tools/components/initialize_oauth.html", initializeOauthTemplateData{
				ID: owner.ID,
			})
			return nil
		}
		if status.Status == oauth.FlowSucceeded {
			// Tell the detail page to reload after auth finishes, without
			// closing an unrelated edit modal.
			c.Header("HX-Trigger", "integration-synced")
		}
		c.HTML(http.StatusOK, "workspace/tools/components/oauth_poll.html", oauthFlowTemplateData{
			IntegrationID: owner.ID,
			FlowID:        flowID,
			Status:        status.Status,
			ErrorCode:     status.ErrorCode,
			ExpiresAt:     status.ExpiresAt,
		})
		return nil
	}

	c.JSON(http.StatusOK, &api.OAuthStatusOutput{
		FlowID:    flowID,
		Status:    status.Status,
		ErrorCode: status.ErrorCode,
		ExpiresAt: status.ExpiresAt,
	})
	return nil
}

//=============================
// OAuth callback
//=============================

var errOAuthOwnerUnsupported = errors.New("oauth owner is not supported")

// OAuthCallbackOptions configures a browser callback for one OAuth flow kind.
// Flow-specific work belongs in OnSuccess; the callback can finish with either
// a safe redirect or a custom success page.
type OAuthCallbackOptions struct {
	Manager       OAuthManager
	FlowKind      oauth.FlowKind
	DefaultTarget func(oauth.Owner) string
	OnSuccess     func(context.Context, oauth.Owner) error
	OnSuccessPage func(*gin.Context, oauth.Owner)
}

// Creates a reusable callback handler for supported browser flows. Unsupported
// flow kinds receive a safe 501 so future flow kinds can use another endpoint.
func NewOAuthCallbackHandler(options OAuthCallbackOptions) gin.HandlerFunc {
	return func(c *gin.Context) {
		setOAuthResponseHeaders(c)
		ctx, _, end := newSpan(c, "oauth.callback",
			attribute.String("oauth.flow_kind", string(options.FlowKind)),
		)
		var callbackErr error
		defer func() { end("OAuth callback handled", callbackErr) }()

		if options.Manager == nil {
			callbackErr = errors.New("oauth manager is unavailable")
			c.String(http.StatusServiceUnavailable, "oauth is unavailable")
			return
		}

		switch options.FlowKind {
		case oauth.FlowKindCode:
			// Authorization-code flows are the only browser callback flow
			// currently implemented.
		default:
			callbackErr = errors.New("oauth callback flow is not supported")
			herr := api.Error(http.StatusNotImplemented, callbackErr, "oauth_flow_not_supported")
			c.JSON(herr.Status, herr.Reply)
			return
		}

		state := strings.TrimSpace(c.Query("state"))
		if state == "" {
			callbackErr = errors.ErrOAuthStateRequired
			herr := oauthCallbackHTTPError(callbackErr)
			c.JSON(herr.Status, herr.Reply)
			return
		}
		code := strings.TrimSpace(c.Query("code"))
		if code == "" && c.Query("error") == "" {
			callbackErr = errors.ErrOAuthCodeRequired
			herr := oauthCallbackHTTPError(callbackErr)
			c.JSON(herr.Status, herr.Reply)
			return
		}

		owner, err := options.Manager.CompleteAuthCode(ctx, oauth.Callback{
			State:  state,
			Code:   code,
			Issuer: c.Query("iss"),
			Error:  c.Query("error"),
		})
		if err != nil {
			callbackErr = err
			herr := oauthCallbackHTTPError(err)
			c.JSON(herr.Status, herr.Reply)
			return
		}

		if options.OnSuccess != nil {
			if err := options.OnSuccess(ctx, owner); err != nil {
				callbackErr = err
				rlog.WarnAttrs(ctx, "OAuth callback post-completion action failed",
					slog.String("owner_id", owner.ID.String()),
					slog.String("error_code", "post_completion_failed"),
				)
			}
		}
		if options.OnSuccessPage != nil {
			options.OnSuccessPage(c, owner)
			return
		}

		fallback := "/"
		if options.DefaultTarget != nil {
			fallback = options.DefaultTarget(owner)
		}
		teltrace.AddSpanEvent(ctx, "oauth.callback.completed",
			attribute.String("oauth.owner_id", owner.ID.String()),
		)
		rlog.InfoAttrs(ctx, "OAuth callback completed",
			slog.String("owner_id", owner.ID.String()),
		)
		c.Redirect(http.StatusSeeOther, fallback)
	}
}

// OAuthCallback is the integration callback entrypoint. The owner switch keeps
// the generic callback reusable when additional OAuth owner types are added.
func (s *Server) OAuthCallback(c *gin.Context) {
	NewOAuthCallbackHandler(OAuthCallbackOptions{
		Manager:  s.oauth,
		FlowKind: oauth.FlowKindCode,
		OnSuccess: func(ctx context.Context, owner oauth.Owner) error {
			switch owner.Kind {
			case oauth.OwnerKindIntegration:
				return s.finishIntegrationOAuthFlow(ctx, owner)
			default:
				return errOAuthOwnerUnsupported
			}
		},
		OnSuccessPage: func(c *gin.Context, _ oauth.Owner) {
			c.HTML(http.StatusOK, "auth/oauth/complete.html", nil)
		},
	})(c)
}

// finishIntegrationOAuthFlow queues capability discovery after an integration
// grant completes. The callback itself stays synchronous and short.
func (s *Server) finishIntegrationOAuthFlow(ctx context.Context, owner oauth.Owner) error {
	if owner.ID.IsZero() {
		return errors.New("integration owner is required")
	}

	// Update the integration status to pending and enqueue a refresh task so
	// that the status poller polls faster as the refresh occurs asynchronously.
	if err := s.store.UpdateIntegrationStatus(ctx, owner.ID, horizontypes.StatusPending); err != nil {
		return err
	}
	if _, err := daikon.Enqueue(
		teltrace.DetachContextForAsync(ctx),
		&refresh.IntegrationRefreshTask{IntegrationID: owner.ID},
	); err != nil {
		rlog.WarnAttrs(ctx, "OAuth callback refresh enqueue failed",
			slog.String("integration_id", owner.ID.String()),
			slog.String("error_code", "refresh_enqueue_failed"),
		)
		return err
	}
	return nil
}

//=============================
// OAuth request validation and error mapping
//=============================

// oauthOwnerFromAPI validates the public owner input and confirms that the
// current owner record exists before starting or inspecting a flow.
func oauthOwnerFromAPI(ctx context.Context, s *Server, input api.OAuthOwner) (oauth.Owner, *errors.HTTPError) {
	owner := oauth.Owner{Kind: input.Kind, ID: input.ID}

	if owner.ID.IsZero() || owner.Kind == oauth.OwnerKindUnknown {
		return oauth.Owner{}, api.Error(http.StatusBadRequest, errors.New("owner is required"), "owner is required")
	}

	switch owner.Kind {
	case oauth.OwnerKindIntegration:
		if _, err := s.store.RetrieveIntegration(ctx, owner.ID); err != nil {
			return oauth.Owner{}, s.ReplyStoreError(err, resource.Integration)
		}
		return owner, nil
	default:
		return oauth.Owner{}, api.Error(http.StatusBadRequest, errors.New("owner kind is not supported"), "owner kind is not supported")
	}
}

// oauthOwnerFromQuery reads the generic owner fields used by status and cancel
// requests, accepting both JSON-style and snake-case query names.
func (s *Server) oauthOwnerFromQuery(ctx context.Context, c *gin.Context) (oauth.Owner, *errors.HTTPError) {
	kind := c.Query("owner_kind")
	if kind == "" {
		kind = c.Query("ownerKind")
	}
	idValue := c.Query("owner_id")
	if idValue == "" {
		idValue = c.Query("ownerId")
	}
	ownerKind, err := oauthtypes.ParseOwnerKind(strings.TrimSpace(kind))
	if err != nil {
		return oauth.Owner{}, api.Error(http.StatusBadRequest, errors.New("owner kind is not supported"), "owner kind is not supported")
	}
	id, err := ulid.Parse(strings.TrimSpace(idValue))
	if err != nil || id.IsZero() {
		return oauth.Owner{}, api.Error(http.StatusBadRequest, errors.New("owner is required"), "owner is required")
	}
	return oauthOwnerFromAPI(ctx, s, api.OAuthOwner{Kind: ownerKind, ID: id})
}

// Extracts the flow ID from the request query or JSON body.
func flowIDFromRequest(c *gin.Context) (string, error) {
	if flowID := strings.TrimSpace(c.Query("flowId")); flowID != "" {
		return flowID, nil
	}
	if flowID := strings.TrimSpace(c.Query("flow_id")); flowID != "" {
		return flowID, nil
	}
	if flowID := strings.TrimSpace(c.PostForm("flowId")); flowID != "" {
		return flowID, nil
	}
	var input struct {
		FlowID string `json:"flowId"`
	}
	if err := c.ShouldBindJSON(&input); err == nil && strings.TrimSpace(input.FlowID) != "" {
		return strings.TrimSpace(input.FlowID), nil
	}
	return "", errors.New("flowId is required")
}

// Keep OAuth responses out of caches and referrer headers.
func setOAuthResponseHeaders(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
}

// oauthHTTPError maps OAuth failures to safe HTTP responses without exposing
// provider details or secret material.
func oauthHTTPError(err error, fallback string) *errors.HTTPError {
	if err == nil {
		return api.Error(http.StatusInternalServerError, errors.New("oauth request failed"), fallback)
	}
	action := oauth.ActionFor(err)
	switch {
	case errors.Is(err, errOAuthOwnerUnsupported):
		return api.Error(http.StatusNotImplemented, errOAuthOwnerUnsupported, "oauth_owner_not_supported")
	case errors.Is(err, mcp.ErrRegistrationRequired),
		action == oauth.ActionRegistration:
		return api.Error(http.StatusConflict, mcp.ErrRegistrationRequired, "registration_required")
	case errors.Is(err, mcp.ErrOAuthRequired),
		action == oauth.ActionAuthorization:
		return api.Error(http.StatusUnauthorized, mcp.ErrOAuthRequired, "authorization_required")
	default:
		rlog.WarnAttrs(context.Background(), "OAuth handler failed",
			slog.String("error_code", "oauth_failed"))
		return api.Error(http.StatusInternalServerError, errors.New("oauth request failed"), fallback)
	}
}

// oauthConfigurationHTTPError maps expected OAuth client configuration failures
// to inline-friendly validation responses without exposing provider details.
func oauthConfigurationHTTPError(err error) *errors.HTTPError {
	if errors.Is(err, mcp.ErrOAuthMetadataMissing) ||
		errors.Is(err, errors.ErrOAuthConfig) ||
		errors.Is(err, errors.ErrOAuthDiscovery) {
		return api.Error(
			http.StatusUnprocessableEntity,
			errors.New("OAuth client configuration could not be applied"),
			"oauth_configuration_invalid",
		)
	}
	return oauthHTTPError(err, "could not configure OAuth client")
}

// configureIntegrationOAuth translates editable API credentials into the
// OAuth manager's manual or dynamic registration mode.
func configureIntegrationOAuth(
	ctx context.Context,
	integrationID ulid.ULID,
	credentials *api.OAuthCredentials,
) error {
	if credentials == nil ||
		(strings.TrimSpace(credentials.ClientID) == "" &&
			strings.TrimSpace(credentials.ClientSecret) == "") {
		return mcp.ConfigureIntegrationOAuth(ctx, integrationID, nil)
	}

	return mcp.ConfigureIntegrationOAuth(ctx, integrationID, &oauth.ClientCredentials{
		ClientID:     credentials.ClientID,
		ClientSecret: credentials.ClientSecret,
	})
}

// oauthCallbackHTTPError returns a generic browser-safe callback error, while
// preserving actionable registration and authorization responses.
func oauthCallbackHTTPError(err error) *errors.HTTPError {
	if errors.Is(err, errOAuthOwnerUnsupported) {
		return api.Error(http.StatusNotImplemented, errOAuthOwnerUnsupported, "oauth_owner_not_supported")
	}
	if action := oauth.ActionFor(err); action != oauth.ActionNone {
		return oauthHTTPError(err, "authorization_failed")
	}
	return api.Error(http.StatusBadRequest, errors.New("oauth callback failed"), "authorization_failed")
}
