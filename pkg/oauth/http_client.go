package oauth

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
	"golang.org/x/oauth2"
)

// refreshLeaseDuration bounds how long another node waits after a crashed
// refresher before it can recover the grant.
const refreshLeaseDuration = 30 * time.Second

// Returns an authenticated resource client after loading or coordinately
// refreshing the owner's durable token.
func (m *FlowManager) HTTPClient(ctx context.Context, owner Owner, resource string) (httpClient *http.Client, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "oauth.http_client", trace.WithAttributes(
		attribute.String("oauth.owner_kind", owner.Kind.String()),
		attribute.String("oauth.owner_id", owner.ID.String()),
	))
	defer func() { end("Authenticated OAuth HTTP client created", err) }()

	// Phase 1: load the grant, token, client registration, and secret needed
	// to build the authenticated transport.
	grant, err := m.storage.LoadOwnerGrant(ctx, owner.Kind, owner.ID)
	if err != nil {
		return nil, err
	}
	if grant == nil || grant.Key.Resource == "" {
		return nil, errors.ErrOAuthConfig
	}
	key := grant.Key
	resource = key.Resource
	if !grant.TokenRef.Valid {
		return nil, errors.ErrOAuthTokenRequired
	}

	token, err := m.storage.LoadToken(ctx, grant.TokenRef.ULID)
	if err != nil {
		return nil, err
	}

	client, err := m.storage.LoadClientByID(ctx, grant.OAuthClientID)
	if err != nil {
		return nil, err
	}

	secret, err := m.clientSecret(ctx, client)
	if err != nil {
		return nil, err
	}

	config := oauth2.Config{
		ClientID:     client.Key.ClientID,
		ClientSecret: secret,
		Endpoint: ProviderMetadata{
			AuthorizationEndpoint: client.AuthorizationEndpoint,
			TokenEndpoint:         client.TokenEndpoint,
		}.Endpoint(client.TokenEndpointAuthMethod),
		Scopes: grant.Scopes,
	}

	// Phase 2: valid tokens use the fast path. Expired tokens enter the
	// distributed refresh lease path so only one Endeavor node refreshes the
	// grant.
	if token.Valid() {
		return m.policy.AuthenticatedClient(token), nil
	}

	// Phase 3: claim a database lease before refreshing. The lease is released
	// even when the provider or token persistence reports an error.
	lease, err := m.storage.ClaimGrantRefresh(ctx, key, refreshLeaseDuration)
	if err != nil {
		rlog.ErrorAttrs(ctx, "OAuth refresh lease claim failed",
			slog.Any("error", err),
			slog.String("owner_id", owner.ID.String()),
			slog.String("resource", resource),
		)
		return nil, err
	}
	if lease == nil {
		rlog.WarnAttrs(ctx, "OAuth token refresh already in progress",
			slog.String("owner_id", owner.ID.String()),
			slog.String("resource", resource),
		)
		return nil, errors.ErrOAuthRefreshInProgress
	}

	teltrace.AddSpanEvent(ctx, "oauth.token.refresh_claimed",
		attribute.String("oauth.lease_id", lease.ID.String()),
	)
	defer func() {
		if releaseErr := m.storage.ReleaseGrantRefresh(ctx, key, lease.ID); releaseErr != nil {
			rlog.WarnAttrs(ctx, "OAuth refresh lease release failed",
				slog.Any("error", releaseErr),
				slog.String("lease_id", lease.ID.String()),
				slog.String("owner_id", owner.ID.String()),
				slog.String("resource", resource),
			)
		}
	}()

	// Another node may have refreshed after the initial read but before this
	// lease was acquired. Reload under lease and use its result when available.
	grant, err = m.storage.LoadGrant(ctx, key)
	if err != nil {
		return nil, err
	}
	if !grant.TokenRef.Valid {
		return nil, errors.ErrOAuthTokenRequired
	}
	token, err = m.storage.LoadToken(ctx, grant.TokenRef.ULID)
	if err != nil {
		return nil, err
	}
	if token.Valid() {
		return m.policy.AuthenticatedClient(token), nil
	}

	// Phase 4: refresh the token and persist the replacement before returning
	// an authenticated client to the caller.
	oauthCtx := context.WithValue(ctx, oauth2.HTTPClient, m.oauthClient)
	token, err = config.TokenSource(oauthCtx, token).Token()
	if err != nil {
		var retrieveErr *oauth2.RetrieveError
		if errors.As(err, &retrieveErr) && retrieveErr.ErrorCode == "invalid_grant" {
			if clearErr := m.storage.ClearGrantToken(ctx, key); clearErr != nil {
				return nil, clearErr
			}
			rlog.WarnAttrs(ctx, "OAuth refresh grant is no longer valid",
				slog.String("lease_id", lease.ID.String()),
				slog.String("owner_id", owner.ID.String()),
				slog.String("resource", resource),
				slog.String("error_code", "invalid_grant"),
			)
			return nil, errors.ErrOAuthTokenRequired
		}
		rlog.ErrorAttrs(ctx, "OAuth token refresh failed",
			slog.String("lease_id", lease.ID.String()),
			slog.String("owner_id", owner.ID.String()),
			slog.String("resource", resource),
			slog.String("error_code", "token_refresh_failed"),
		)
		return nil, err
	}

	if err = m.storage.SaveGrantToken(ctx, key, token); err != nil {
		rlog.ErrorAttrs(ctx, "OAuth refreshed token persistence failed",
			slog.Any("error", err),
			slog.String("lease_id", lease.ID.String()),
			slog.String("owner_id", owner.ID.String()),
			slog.String("resource", resource),
		)
		return nil, err
	}
	teltrace.AddSpanEvent(ctx, "oauth.token.refreshed")

	return m.policy.AuthenticatedClient(token), nil
}

// clientSecret loads the encrypted client secret only when the registration
// requires one; public-client registrations return an empty secret.
func (m *FlowManager) clientSecret(ctx context.Context, client *store.ClientRecord) (string, error) {
	if !client.ClientSecretRef.Valid {
		return "", nil
	}

	return m.storage.LoadClientSecret(ctx, client.ClientSecretRef.ULID)
}
