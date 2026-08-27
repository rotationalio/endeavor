package oauth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
	"golang.org/x/oauth2"
)

// Creates and persists a single-use authorization-code flow using backend
// resource and scope state.
func (m *FlowManager) BeginAuthCode(ctx context.Context, owner Owner, options AuthorizationOptions) (authorization Authorization, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "oauth.begin", trace.WithAttributes(
		attribute.String("oauth.owner_kind", owner.Kind.String()),
		attribute.String("oauth.owner_id", owner.ID.String()),
	))
	defer func() { end("OAuth authorization flow created", err) }()

	// Phase 1: resolve the persisted grant. This keeps the browser flow
	// attached to the same owner, resource, and registered OAuth client
	// throughout its lifetime.
	grant, err := m.storage.LoadOwnerGrant(ctx, owner.Kind, owner.ID)
	if err != nil {
		return Authorization{}, err
	}
	if grant == nil || grant.Key.Resource == "" {
		return Authorization{}, errors.ErrOAuthConfig
	}
	key := grant.Key
	options.Resource = key.Resource

	client, err := m.storage.LoadClientByID(ctx, grant.OAuthClientID)
	if err != nil {
		return Authorization{}, err
	}
	if client.AuthorizationEndpoint == "" || client.TokenEndpoint == "" {
		return Authorization{}, errors.ErrOAuthConfig
	}

	secret, err := m.clientSecret(ctx, client)
	if err != nil {
		return Authorization{}, err
	}

	// Phase 2: build the PKCE authorization request from endpoints validated
	// and persisted during configuration. Only the hash of state and
	// the encrypted verifier are persisted; neither raw secret is stored in SQL.
	verifier := oauth2.GenerateVerifier()
	state := ulid.MakeSecure().String()

	config := oauth2.Config{
		ClientID:     client.Key.ClientID,
		ClientSecret: secret,
		Endpoint: ProviderMetadata{
			AuthorizationEndpoint: client.AuthorizationEndpoint,
			TokenEndpoint:         client.TokenEndpoint,
		}.Endpoint(client.TokenEndpointAuthMethod),
		RedirectURL: options.RedirectURL,
		Scopes:      append([]string(nil), grant.Scopes...),
	}

	// The state and challenge are sent to the provider; the flow record below
	// makes the callback verifiable and recoverable on another node.
	url := config.AuthCodeURL(state,
		oauth2.SetAuthURLParam("resource", options.Resource),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("code_challenge", oauth2.S256ChallengeFromVerifier(verifier)),
	)

	flow := store.FlowRecord{
		ID:            ulid.MakeSecure(),
		Owner:         key,
		OAuthClientID: client.ID,
		FlowKind:      types.FlowKindCode,
		GrantType:     types.GrantTypeAuthorizationCode,
		StateHash:     hashState(state),
		CodeVerifier:  verifier,
		RedirectURL:   config.RedirectURL,
		Status:        types.FlowAwaiting,
		ExpiresAt:     time.Now().Add(10 * time.Minute),
	}

	// Phase 3: persist the durable, single-use flow before returning the URL.
	// This is what lets another Endeavor node receive and claim the callback.
	// The URL is not persisted anywhere, so it is not reused. Start a new flow
	// if the flow URL is lost or fails.
	if err = m.flows.CreateFlow(ctx, flow); err != nil {
		rlog.ErrorAttrs(ctx, "OAuth flow persistence failed",
			slog.Any("error", err),
			slog.String("flow_id", flow.ID.String()),
			slog.String("owner_id", owner.ID.String()),
		)
		return Authorization{}, err
	}

	teltrace.AddSpanEvent(ctx, "oauth.flow.awaiting",
		attribute.String("oauth.flow_id", flow.ID.String()),
	)

	return Authorization{FlowID: flow.ID.String(), URL: url}, nil
}

// Consumes a claimed authorization-code callback and persists the resulting
// token before publishing successful status.
func (m *FlowManager) CompleteAuthCode(ctx context.Context, callback Callback) (owner Owner, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "oauth.complete")
	defer func() { end("OAuth authorization flow completed", err) }()

	// Phase 1: claim the durable single-use flow. The code exchange proceeds
	// only after one node has won the callback race.
	if callback.State == "" {
		return Owner{}, errors.ErrOAuthStateRequired
	}
	flow, err := m.flows.ClaimFlow(ctx, hashState(callback.State))
	if err != nil {
		rlog.ErrorAttrs(ctx, "OAuth flow claim failed", slog.Any("error", err))
		return Owner{}, err
	}
	if flow == nil {
		return Owner{}, errors.ErrOAuthFlowNotFound
	}

	// The verifier is short-lived secret material. Always attempt cleanup
	// after claiming the flow, including denial, exchange failure, and
	// persistence errors.
	defer func() {
		if !flow.CodeVerifierSecretRef.Valid {
			return
		}
		if cleanupErr := m.flows.DeleteCodeVerifier(ctx, flow.CodeVerifierSecretRef.ULID); cleanupErr != nil {
			rlog.WarnAttrs(ctx, "OAuth PKCE verifier cleanup failed",
				slog.Any("error", cleanupErr),
				slog.String("flow_id", flow.ID.String()),
			)
		}
	}()

	// FinishFlow records the failure before returning the public error. The
	// callback can therefore never remain indefinitely in the claimed state.
	fail := func(cause error) (Owner, error) {
		_ = m.flows.FinishFlow(ctx, flow.ID, types.FlowFailed, flowErrorCode(cause))
		rlog.ErrorAttrs(ctx, "OAuth flow completion failed",
			slog.String("error_code", flowErrorCode(cause)),
			slog.String("flow_id", flow.ID.String()),
			slog.String("owner_id", flow.Owner.OwnerID.String()),
		)
		return Owner{}, cause
	}

	// A provider denial is terminal for this flow and does not proceed to
	// client lookup or token exchange.
	if callback.Error != "" {
		return fail(fmt.Errorf("%w: %s", errors.ErrOAuthAuthorizationDenied, callback.Error))
	}
	if strings.TrimSpace(callback.Code) == "" {
		return fail(errors.ErrOAuthCodeRequired)
	}

	// Phase 2: load the client and current provider metadata only after the
	// callback has been claimed. This prevents duplicate callbacks from
	// performing network or secret work.
	client, err := m.storage.LoadClientByID(ctx, flow.OAuthClientID)
	if err != nil {
		return fail(err)
	}

	secret, err := m.clientSecret(ctx, client)
	if err != nil {
		return fail(err)
	}

	if callback.Issuer != "" &&
		strings.TrimRight(callback.Issuer, "/") != strings.TrimRight(client.Key.Issuer, "/") {
		return fail(errors.ErrOAuthCallbackIssuerMismatch)
	}

	if !flow.CodeVerifierSecretRef.Valid {
		return fail(errors.ErrOAuthConfig)
	}

	// Phase 3: load the encrypted PKCE verifier and prepare the token
	// exchange configuration.
	verifier, err := m.flows.LoadCodeVerifier(ctx, flow.CodeVerifierSecretRef.ULID)
	if err != nil {
		return fail(err)
	}

	config := oauth2.Config{
		ClientID:     client.Key.ClientID,
		ClientSecret: secret,
		Endpoint: ProviderMetadata{
			AuthorizationEndpoint: client.AuthorizationEndpoint,
			TokenEndpoint:         client.TokenEndpoint,
		}.Endpoint(client.TokenEndpointAuthMethod),
		RedirectURL: flow.RedirectURL,
		Scopes:      client.Scopes,
	}

	// Phase 4: exchange the one-time authorization code, persist the token,
	// and only then mark the flow successful. A successful status always
	// implies a usable grant.
	exchangeCtx := context.WithValue(ctx, oauth2.HTTPClient, m.oauthClient)
	token, err := config.Exchange(exchangeCtx, callback.Code, oauth2.VerifierOption(verifier))
	if err != nil {
		return fail(fmt.Errorf("%w: %w", errors.ErrOAuthCodeExchange, err))
	}
	if err = m.storage.SaveGrantToken(ctx, flow.Owner, token); err != nil {
		return fail(err)
	}
	teltrace.AddSpanEvent(ctx, "oauth.token.persisted",
		attribute.String("oauth.flow_id", flow.ID.String()),
	)

	// Finalize the flow after token persistence. If finalization fails, return
	// the error rather than reporting a successful authorization.
	if err = m.flows.FinishFlow(ctx, flow.ID, types.FlowSucceeded, ""); err != nil {
		rlog.ErrorAttrs(ctx, "OAuth flow finalization failed",
			slog.Any("error", err),
			slog.String("flow_id", flow.ID.String()),
			slog.String("owner_id", flow.Owner.OwnerID.String()),
		)
		return Owner{}, err
	}

	return Owner{Kind: flow.Owner.OwnerKind, ID: flow.Owner.OwnerID}, nil
}

// Cancels a pending flow only when it belongs to the supplied owner.
func (m *FlowManager) Cancel(ctx context.Context, owner Owner, flowID string) (err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "oauth.cancel", trace.WithAttributes(
		attribute.String("oauth.owner_kind", owner.Kind.String()),
		attribute.String("oauth.owner_id", owner.ID.String()),
		attribute.String("oauth.flow_id", flowID),
	))
	defer func() { end("OAuth authorization flow canceled", err) }()

	id, err := ulid.Parse(flowID)
	if err != nil {
		return err
	}

	// Phase 1: load the flow under the owner's scope. The loaded record gives
	// us the verifier reference needed for cleanup after cancellation.
	key := store.GrantKey{
		OwnerKind: owner.Kind,
		OwnerID:   owner.ID,
	}
	flow, err := m.flows.LoadFlow(ctx, key, id)
	if err != nil {
		return err
	}

	// Phase 2: perform the backend's atomic cancellation transition.
	if err = m.flows.CancelFlow(ctx, key, id); err != nil {
		rlog.ErrorAttrs(ctx, "OAuth flow cancellation failed",
			slog.Any("error", err),
			slog.String("flow_id", flowID),
			slog.String("owner_id", owner.ID.String()),
		)
		return err
	}

	// Phase 3: delete the verifier after the row no longer references it.
	if flow.CodeVerifierSecretRef.Valid {
		if cleanupErr := m.flows.DeleteCodeVerifier(ctx, flow.CodeVerifierSecretRef.ULID); cleanupErr != nil {
			rlog.WarnAttrs(ctx, "OAuth PKCE verifier cleanup failed",
				slog.Any("error", cleanupErr),
				slog.String("flow_id", flowID),
			)
		}
	}
	teltrace.AddSpanEvent(ctx, "oauth.flow.canceled",
		attribute.String("oauth.flow_id", flowID),
	)

	return nil
}

// Returns only the safe, owner-scoped public state of a durable flow.
func (m *FlowManager) Status(ctx context.Context, owner Owner, flowID string) (status FlowStatusResponse, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "oauth.status", trace.WithAttributes(
		attribute.String("oauth.owner_kind", owner.Kind.String()),
		attribute.String("oauth.owner_id", owner.ID.String()),
		attribute.String("oauth.flow_id", flowID),
	))
	defer func() { end("OAuth authorization flow status loaded", err) }()

	// Parse the public flow identifier before querying storage.
	id, err := ulid.Parse(flowID)
	if err != nil {
		return FlowStatusResponse{}, err
	}
	key := store.GrantKey{
		OwnerKind: owner.Kind,
		OwnerID:   owner.ID,
	}
	flow, err := m.flows.LoadFlow(ctx, key, id)
	if err != nil {
		return FlowStatusResponse{}, err
	}

	teltrace.AddSpanEvent(ctx, "oauth.flow.status_loaded",
		attribute.String("oauth.flow_id", flowID),
		attribute.String("oauth.status", flow.Status.String()),
	)

	if (flow.Status == types.FlowAwaiting || flow.Status == types.FlowCompleting) &&
		time.Now().After(flow.ExpiresAt) {
		return FlowStatusResponse{
			Status:    types.FlowFailed,
			ErrorCode: "authorization_expired",
			ExpiresAt: flow.ExpiresAt,
		}, nil
	}
	return FlowStatusResponse{
		Status:    flow.Status,
		ErrorCode: flow.Error,
		ExpiresAt: flow.ExpiresAt,
	}, nil
}

// Maps internal callback failures to the small safe set stored in durable
// public flow state.
func flowErrorCode(err error) string {
	switch {
	case errors.Is(err, errors.ErrOAuthAuthorizationDenied):
		return "authorization_denied"
	case errors.Is(err, errors.ErrOAuthCallbackIssuerMismatch):
		return "issuer_mismatch"
	case errors.Is(err, errors.ErrOAuthCodeRequired):
		return "code_required"
	case errors.Is(err, errors.ErrOAuthCodeExchange):
		return "code_exchange_failed"
	default:
		return "authorization_failed"
	}
}
