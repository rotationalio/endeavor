package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/mcp/refresh"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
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
}

// OAuthBegin starts a durable, owner-scoped authorization flow.
func (s *Server) OAuthBegin(ctx context.Context, c *gin.Context) *errors.HTTPError {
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

	// Use the integration endpoint when the caller does not provide a
	// resource URL. Other owner types can provide their own resource later.
	resourceURL := strings.TrimSpace(input.Resource)
	if resourceURL == "" && owner.Kind == oauth.OwnerKindIntegration {
		integration, retrieveErr := s.store.RetrieveIntegration(ctx, owner.ID)
		if retrieveErr != nil {
			return s.ReplyStoreError(retrieveErr, resource.Integration)
		}
		resourceURL = integration.Endpoint.String
	}
	if resourceURL == "" {
		return api.Error(http.StatusBadRequest, errors.New("resource is required"), "resource is required")
	}

	// Keep the return target inside the application before placing it in the
	// OAuth redirect URL.
	redirectURL := s.conf.Origin + mcp.OAuthCallbackPath
	if target := safeReturnTarget(input.ReturnTarget, ""); target != "" {
		redirectURL += "?return_target=" + url.QueryEscape(target)
	}

	authorization, oauthErr := s.oauth.BeginAuthCode(ctx, oauth.Owner{
		Kind: oauth.OwnerKindIntegration,
		ID:   owner.ID,
	}, oauth.AuthorizationOptions{
		Resource:    resourceURL,
		RedirectURL: redirectURL,
		Scopes:      input.Scopes,
	})
	if oauthErr != nil {
		return oauthHTTPError(oauthErr, "could not start OAuth authorization")
	}

	c.JSON(http.StatusOK, &api.OAuthBeginOutput{
		FlowID:           authorization.FlowID,
		AuthorizationURL: authorization.URL,
	})
	return nil
}

// OAuthCancel cancels one durable flow for its owner.
func (s *Server) OAuthCancel(ctx context.Context, c *gin.Context) *errors.HTTPError {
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

	c.JSON(http.StatusOK, gin.H{"cancelled": true, "flowId": flowID})
	return nil
}

// OAuthStatus returns only public durable-flow state.
func (s *Server) OAuthStatus(ctx context.Context, c *gin.Context) *errors.HTTPError {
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

	statusError := ""
	if status.Error != "" {
		statusError = "authorization failed"
	}

	c.JSON(http.StatusOK, &api.OAuthStatusOutput{
		FlowID:           flowID,
		Status:           status.Status,
		AuthorizationURL: status.AuthorizationURL,
		Error:            statusError,
	})
	return nil
}

//=============================
// OAuth callback
//=============================

var errOAuthOwnerUnsupported = errors.New("oauth owner is not supported")

// OAuthCallbackOptions configures a browser callback for one OAuth flow kind.
// Flow-specific work belongs in OnSuccess; the callback itself only completes
// the flow and returns a safe redirect.
type OAuthCallbackOptions struct {
	Manager       OAuthManager
	FlowKind      oauth.FlowKind
	DefaultTarget func(oauth.Owner) string
	OnSuccess     func(context.Context, oauth.Owner) error
}

// NewOAuthCallbackHandler creates a reusable callback handler for supported
// browser-based OAuth flows. Unsupported flow kinds receive a safe 501
// response, allowing future non-browser flows to use a different endpoint.
func NewOAuthCallbackHandler(options OAuthCallbackOptions) gin.HandlerFunc {
	return func(c *gin.Context) {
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

		owner, err := options.Manager.CompleteAuthCode(ctx, oauth.Callback{
			State:  state,
			Code:   c.Query("code"),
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
				// Completion already succeeded. A post-completion action must
				// not make the browser retry a one-time callback.
				callbackErr = err
				rlog.WarnAttrs(ctx, "OAuth callback post-completion action failed",
					slog.String("owner_id", owner.ID.String()),
					slog.String("error_code", "post_completion_failed"),
				)
				herr := oauthCallbackHTTPError(err)
				c.JSON(herr.Status, herr.Reply)
				return
			}
		}

		fallback := "/"
		if options.DefaultTarget != nil {
			fallback = options.DefaultTarget(owner)
		}
		target := safeReturnTarget(c.Query("return_target"), fallback)
		teltrace.AddSpanEvent(ctx, "oauth.callback.completed",
			attribute.String("oauth.owner_id", owner.ID.String()),
		)
		rlog.InfoAttrs(ctx, "OAuth callback completed",
			slog.String("owner_id", owner.ID.String()),
		)
		c.Redirect(http.StatusSeeOther, target)
	}
}

// OAuthCallback is the integration callback entrypoint. The owner switch keeps
// the generic callback reusable when additional OAuth owner types are added.
func (s *Server) OAuthCallback(c *gin.Context) {
	NewOAuthCallbackHandler(OAuthCallbackOptions{
		Manager:  s.oauth,
		FlowKind: oauth.FlowKindCode,
		DefaultTarget: func(owner oauth.Owner) string {
			switch owner.Kind {
			case oauth.OwnerKindIntegration:
				// TODO: update this when the mcp oauth UI is implemented for the `/tools/` again
				return "/tools/" + owner.ID.String() + "?oauth=complete"
			default:
				return "/"
			}
		},
		OnSuccess: func(ctx context.Context, owner oauth.Owner) error {
			switch owner.Kind {
			case oauth.OwnerKindIntegration:
				return s.finishIntegrationOAuthFlow(ctx, owner)
			default:
				return errOAuthOwnerUnsupported
			}
		},
	})(c)
}

// finishIntegrationOAuthFlow queues capability discovery after an integration
// grant completes. The callback itself stays synchronous and short.
func (s *Server) finishIntegrationOAuthFlow(ctx context.Context, owner oauth.Owner) error {
	if owner.ID.IsZero() {
		return errors.New("integration owner is required")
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
	ownerKind, err := types.ParseOwnerKind(strings.TrimSpace(kind))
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

// safeReturnTarget accepts only local application paths to prevent open
// redirects after OAuth completes.
func safeReturnTarget(target, fallback string) string {
	target = strings.TrimSpace(target)
	if target == "" {
		return fallback
	}
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") {
		return fallback
	}
	return target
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
