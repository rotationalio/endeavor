package oauth

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// Configure stores or updates an owner's OIDC client configuration.
func (m *FlowManager) Configure(ctx context.Context, owner Owner, config ClientConfig) (err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "oauth.configure", trace.WithAttributes(
		attribute.String("oauth.owner_kind", owner.Kind.String()),
		attribute.String("oauth.owner_id", owner.ID.String()),
		attribute.String("oauth.resource", config.Resource),
		attribute.String("oauth.registration", config.Registration.String()),
	))
	defer func() { end("OAuth client configured", err) }()

	// Validate the owner and registration mode before doing network discovery.
	if owner.ID.IsZero() ||
		owner.Kind == types.OwnerKindUnknown ||
		strings.TrimSpace(config.Issuer) == "" ||
		strings.TrimSpace(config.Resource) == "" {
		return errors.ErrOAuthConfig
	}
	if config.Registration == types.RegistrationTypeManual && strings.TrimSpace(config.ClientID) == "" {
		return errors.ErrOAuthClientIDRequired
	}

	// Look up the persisted registration before attempting dynamic registration.
	// For dynamic mode, an empty client ID means any existing registration for
	// this issuer and registration type.
	clientKey := store.ClientKey{
		Issuer:       config.Issuer,
		ClientID:     config.ClientID,
		Registration: config.Registration,
	}
	existing, loadErr := m.storage.LoadClient(ctx, clientKey)
	if loadErr != nil && !errors.Is(loadErr, errors.ErrNotFound) {
		rlog.ErrorAttrs(ctx, "OAuth client registration lookup failed",
			slog.Any("error", loadErr),
			slog.String("issuer", config.Issuer),
			slog.String("owner_id", owner.ID.String()),
		)
		return loadErr
	}
	if existing != nil {
		// Reuse the stored client identity and encrypted secret reference. Setting
		// "" for the secret ensures that the stored secret is re-used.
		config.ClientID = existing.Key.ClientID
		config.ClientSecret = ""
		clientKey.ClientID = existing.Key.ClientID
		teltrace.AddSpanEvent(ctx, "oauth.client.reused", attribute.String("oauth.client_id", existing.ID.String()))
	}

	// Discovery is still required to validate the issuer and refresh its
	// authorization and token endpoints, but it no longer implies registration.
	metadata, err := discoverProvider(ctx, config.Issuer)
	if err != nil {
		rlog.ErrorAttrs(ctx, "OAuth authorization-server discovery failed",
			slog.Any("error", err),
			slog.String("issuer", config.Issuer),
			slog.String("owner_id", owner.ID.String()),
		)
		return fmt.Errorf("%w: %w", errors.ErrOAuthDiscovery, err)
	}
	grantType := config.GrantType
	if grantType == "" {
		grantType = GrantTypeAuthorizationCode
	}
	authMethod := config.TokenEndpointAuthMethod
	if authMethod == "" {
		authMethod = TokenEndpointAuthMethodBasic
	}
	endpoint := metadata.Endpoint(authMethod)

	// Dynamic registration is only needed when no reusable registration was
	// found. The returned credentials are persisted for future configure calls.
	if existing == nil && config.Registration == types.RegistrationTypeDynamic {
		app, registerErr := registerClient(ctx, metadata, config, grantType, authMethod)
		if registerErr != nil {
			rlog.ErrorAttrs(ctx, "OIDC dynamic registration failed",
				slog.Any("error", registerErr),
				slog.String("issuer", config.Issuer),
				slog.String("owner_id", owner.ID.String()),
			)
			return fmt.Errorf("%w: %w", errors.ErrOAuthDynamicRegistration, registerErr)
		}
		config.ClientID = app.ClientID
		config.ClientSecret = app.ClientSecret
		clientKey.ClientID = app.ClientID
		if app.TokenEndpointAuthMethod != "" {
			authMethod = types.TokenEndpointAuthMethod(app.TokenEndpointAuthMethod)
		}
	}

	// Prepare the client record and store it.
	client := store.ClientRecord{
		ID:                      ulid.MakeSecure(),
		Key:                     clientKey,
		AuthorizationEndpoint:   endpoint.AuthURL,
		TokenEndpoint:           endpoint.TokenURL,
		RegistrationEndpoint:    metadata.RegistrationEndpoint,
		TokenEndpointAuthMethod: authMethod,
		Scopes:                  append([]string(nil), config.Scopes...),
	}
	if existing != nil {
		client.ID = existing.ID
		client.ClientSecretRef = existing.ClientSecretRef
		if existing.TokenEndpointAuthMethod != "" {
			client.TokenEndpointAuthMethod = existing.TokenEndpointAuthMethod
		}
	}
	if err = m.storage.SaveClient(ctx, client, store.ClientSecretMaterial{ClientSecret: config.ClientSecret}); err != nil {
		rlog.ErrorAttrs(ctx, "OAuth client registration persistence failed",
			slog.Any("error", err),
			slog.String("issuer", config.Issuer),
			slog.String("client_id", config.ClientID),
		)
		return err
	}
	teltrace.AddSpanEvent(ctx, "oauth.client.persisted",
		attribute.String("oauth.client_id", client.ID.String()),
	)

	// Obtain a grant for the client and owner, then persist it.
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: config.Resource}
	grant := store.GrantRecord{
		Key:           key,
		OAuthClientID: client.ID,
		GrantType:     grantType,
		Scopes:        append([]string(nil), config.Scopes...),
	}
	if existing, loadErr := m.storage.LoadGrant(ctx, key); loadErr == nil {
		grant.ID = existing.ID
		grant.TokenRef = existing.TokenRef
		grant.TokenExpiry = existing.TokenExpiry
		grant.GrantType = existing.GrantType
		grant.RefreshLeaseID = existing.RefreshLeaseID
		grant.RefreshLeaseExpiresAt = existing.RefreshLeaseExpiresAt
	}
	if err = m.storage.SaveGrant(ctx, grant); err != nil {
		rlog.ErrorAttrs(ctx, "OAuth grant persistence failed",
			slog.Any("error", err),
			slog.String("owner_id", owner.ID.String()),
			slog.String("client_id", client.ID.String()),
			slog.String("resource", config.Resource),
		)
		return err
	}
	teltrace.AddSpanEvent(ctx, "oauth.grant.persisted")

	return nil
}
