package oauth

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	endeavorhttp "go.rtnl.ai/endeavor/pkg/http"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
	"golang.org/x/oauth2"
)

// refreshLeaseDuration bounds how long another node waits after a crashed
// refresher before it can recover the grant.
const refreshLeaseDuration = 30 * time.Second

// HTTPClient returns an authenticated client for an owner's protected resource.
func (m *FlowManager) HTTPClient(ctx context.Context, owner Owner, resource string) (httpClient *http.Client, err error) {
	// x/oauth2 uses this context value for token requests and as the base
	// transport for the authenticated client it constructs.
	ctx = context.WithValue(ctx, oauth2.HTTPClient, endeavorhttp.DefaultClient)

	ctx, _, end := teltrace.StartSpan(ctx, tracer, "oauth.http_client", trace.WithAttributes(
		attribute.String("oauth.owner_kind", owner.Kind.String()),
		attribute.String("oauth.owner_id", owner.ID.String()),
		attribute.String("oauth.resource", resource),
	))
	defer func() { end("Authenticated OAuth HTTP client created", err) }()

	// Phase 1: load the grant, token, client registration, and secret needed
	// to build the authenticated transport.
	key := store.GrantKey{
		OwnerKind: owner.Kind,
		OwnerID:   owner.ID,
		Resource:  resource,
	}

	grant, err := m.storage.LoadGrant(ctx, key)
	if err != nil {
		return nil, err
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

	metadata, err := discoverProvider(ctx, client.Key.Issuer)
	if err != nil {
		return nil, err
	}
	config := oauth2.Config{
		ClientID:     client.Key.ClientID,
		ClientSecret: secret,
		Endpoint:     metadata.Endpoint(client.TokenEndpointAuthMethod),
		Scopes:       grant.Scopes,
	}

	// Phase 2: valid tokens use the fast path. Expired tokens enter the
	// distributed refresh lease path so only one Endeavor node refreshes the
	// grant.
	if token.Valid() {
		return config.Client(ctx, token), nil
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
		attribute.String("oauth.client_id", client.ID.String()),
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

	// Phase 4: refresh the token and persist the replacement before returning
	// an authenticated client to the caller.
	token, err = config.TokenSource(ctx, token).Token()
	if err != nil {
		rlog.ErrorAttrs(ctx, "OAuth token refresh failed",
			slog.Any("error", err),
			slog.String("lease_id", lease.ID.String()),
			slog.String("owner_id", owner.ID.String()),
			slog.String("resource", resource),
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
	teltrace.AddSpanEvent(ctx, "oauth.token.refreshed",
		attribute.String("oauth.client_id", client.ID.String()),
	)

	return config.Client(ctx, token), nil
}

// clientSecret loads the encrypted client secret only when the registration
// requires one; public-client registrations return an empty secret.
func (m *FlowManager) clientSecret(ctx context.Context, client *store.ClientRecord) (string, error) {
	if !client.ClientSecretRef.Valid {
		return "", nil
	}

	return m.storage.LoadClientSecret(ctx, client.ClientSecretRef.ULID)
}
