package oauth

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/errors"
	oauthhttp "go.rtnl.ai/endeavor/pkg/oauth/http"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// Stores or updates an owner's OIDC client configuration and grant as one
// durable replacement.
func (m *FlowManager) Configure(ctx context.Context, owner Owner, config ClientConfig) (err error) {
	config.Issuer = strings.TrimRight(strings.TrimSpace(config.Issuer), "/")
	config.Resource = strings.TrimSpace(config.Resource)
	config.Scopes = normalizeScopes(config.Scopes)
	var clientID, clientSecret string
	if config.Credentials != nil {
		clientID = strings.TrimSpace(config.Credentials.ClientID)
		clientSecret = config.Credentials.ClientSecret
	}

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
		config.Issuer == "" ||
		config.Resource == "" {
		return errors.ErrOAuthConfig
	}
	if config.Registration == types.RegistrationTypeUnknown {
		return errors.ErrOAuthConfig
	}
	if config.Registration == types.RegistrationTypeManual &&
		config.Credentials != nil &&
		clientID == "" {
		return errors.ErrOAuthClientIDRequired
	}

	// Look up the persisted registration before attempting dynamic registration.
	// For dynamic mode, an empty client ID means any existing registration for
	// this issuer and registration type.
	clientKey := store.ClientKey{
		Issuer:       config.Issuer,
		ClientID:     clientID,
		Registration: config.Registration,
	}
	existing, loadErr := m.storage.LoadClient(ctx, clientKey)
	if errors.Is(loadErr, errors.ErrNotFound) &&
		config.Registration == types.RegistrationTypeManual &&
		clientID != "" {
		// This is an uncommon edge case: the user provides a client ID that is
		// the same as an existing dynamic registration. Reuse the existing
		// registration.
		existing, loadErr = m.storage.LoadClient(ctx, store.ClientKey{
			Issuer:       config.Issuer,
			ClientID:     clientID,
			Registration: types.RegistrationTypeDynamic,
		})
	}
	if loadErr != nil && !errors.Is(loadErr, errors.ErrNotFound) {
		rlog.ErrorAttrs(ctx, "OAuth client registration lookup failed",
			slog.String("error_code", "client_lookup_failed"),
			slog.String("issuer", config.Issuer),
			slog.String("owner_id", owner.ID.String()),
		)
		return loadErr
	}
	if config.Registration == types.RegistrationTypeManual &&
		config.Credentials == nil &&
		existing == nil {
		return errors.ErrOAuthClientIDRequired
	}

	// Discovery is still required to validate the issuer and refresh its
	// authorization and token endpoints, but it no longer implies registration.
	discoveryCtx, cancel := context.WithTimeout(ctx, oauthhttp.BootstrapTimeout)
	defer cancel()
	metadata, err := discoverProvider(discoveryCtx, config.Issuer, m.policy, m.oauthClient)
	if err != nil {
		rlog.ErrorAttrs(ctx, "OAuth authorization-server discovery failed",
			slog.String("error_code", "provider_discovery_failed"),
			slog.String("owner_id", owner.ID.String()),
		)
		return fmt.Errorf("%w: %w", errors.ErrOAuthDiscovery, err)
	}
	grantType := config.GrantType
	if grantType == "" {
		grantType = GrantTypeAuthorizationCode
	}

	var authMethod TokenEndpointAuthMethod
	if existing != nil && config.Registration == types.RegistrationTypeDynamic {
		clientKey.ClientID = existing.Key.ClientID
		authMethod = existing.TokenEndpointAuthMethod
		teltrace.AddSpanEvent(ctx, "oauth.client.reused",
			attribute.String("oauth.client_id", existing.ID.String()))
	} else if config.Registration == types.RegistrationTypeManual {
		if config.Credentials == nil {
			if existing == nil {
				return errors.ErrOAuthClientIDRequired
			}
			clientKey.ClientID = existing.Key.ClientID
			authMethod = existing.TokenEndpointAuthMethod
		} else {
			authMethod, err = selectManualAuthMethod(metadata, *config.Credentials, config.TokenEndpointAuthMethod)
			if err != nil {
				return err
			}
		}
	} else {
		authMethod, err = selectDynamicAuthMethod(metadata, config.TokenEndpointAuthMethod)
		if err != nil {
			return err
		}
	}

	// Dynamic registration is only needed when no reusable registration was
	// found. The returned credentials are persisted for future configure calls.
	if existing == nil && config.Registration == types.RegistrationTypeDynamic {
		app, registerErr := registerClient(discoveryCtx, m.oauthClient, metadata, config, grantType, authMethod)
		if registerErr != nil {
			rlog.ErrorAttrs(ctx, "OIDC dynamic registration failed",
				slog.String("error_code", "dynamic_registration_failed"),
				slog.String("owner_id", owner.ID.String()),
			)
			return fmt.Errorf("%w: %w", errors.ErrOAuthDynamicRegistration, registerErr)
		}

		clientSecret = app.ClientSecret
		clientKey.ClientID = app.ClientID

		if app.TokenEndpointAuthMethod != "" {
			authMethod = types.TokenEndpointAuthMethod(app.TokenEndpointAuthMethod)
		} else if app.ClientSecret == "" {
			authMethod = TokenEndpointAuthMethodNone
		}

		if authMethod == TokenEndpointAuthMethodNone {
			// A provider may return a secret even though the public client does
			// not authenticate at the token endpoint. Do not retain unused
			// secret material.
			clientSecret = ""
		} else if clientSecret == "" {
			return fmt.Errorf(
				"%w: dynamic registration returned no client secret for %s",
				errors.ErrOAuthRegistrationRequired,
				authMethod,
			)
		}
	}

	// Prepare the client record.
	endpoint := metadata.Endpoint(authMethod)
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
		if authMethod != TokenEndpointAuthMethodNone {
			client.ClientSecretRef = existing.ClientSecretRef
		}
	}

	// Obtain a grant for the client and owner.
	key := store.GrantKey{OwnerKind: owner.Kind, OwnerID: owner.ID, Resource: config.Resource}
	grant := store.GrantRecord{
		ID:            ulid.MakeSecure(),
		Key:           key,
		OAuthClientID: client.ID,
		GrantType:     grantType,
		Scopes:        append([]string(nil), config.Scopes...),
	}

	// Store the client and grant in one atomic transaction.
	if err = m.storage.SaveClientGrant(
		ctx,
		client,
		store.ClientSecretMaterial{ClientSecret: clientSecret},
		grant,
	); err != nil {
		rlog.ErrorAttrs(ctx, "OAuth client and grant persistence failed",
			slog.String("error_code", "configuration_persistence_failed"),
			slog.String("owner_id", owner.ID.String()),
			slog.String("resource", config.Resource),
		)
		return err
	}
	teltrace.AddSpanEvent(ctx, "oauth.client.persisted",
		attribute.String("oauth.client_id", client.ID.String()),
	)
	teltrace.AddSpanEvent(ctx, "oauth.grant.persisted")

	return nil
}

// Configured reports whether an owner has a persisted OAuth grant and client
// configuration. It intentionally does not inspect or expose secret material.
func (m *FlowManager) Configured(ctx context.Context, owner Owner) (bool, error) {
	if m == nil || m.storage == nil || owner.ID.IsZero() || owner.Kind == OwnerKindUnknown {
		return false, errors.ErrOAuthConfig
	}

	grant, err := m.storage.LoadOwnerGrant(ctx, owner.Kind, owner.ID)
	if errors.Is(err, errors.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if grant == nil {
		return false, nil
	}
	if _, err = m.storage.LoadClientByID(ctx, grant.OAuthClientID); errors.Is(err, errors.ErrNotFound) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return true, nil
}

// Selects token authentication from explicit manual credential semantics and
// the methods advertised by the provider.
func selectManualAuthMethod(
	metadata ProviderMetadata,
	credentials ClientCredentials,
	requested TokenEndpointAuthMethod,
) (TokenEndpointAuthMethod, error) {
	hasSecret := credentials.ClientSecret != ""

	// Validate a public client.
	if !hasSecret {
		if requested != "" && requested != TokenEndpointAuthMethodNone {
			return "", fmt.Errorf("%w: public clients require token endpoint auth method none", errors.ErrOAuthRegistrationRequired)
		}
		if !supportsTokenAuthMethod(metadata, TokenEndpointAuthMethodNone) {
			return "", fmt.Errorf("%w: provider does not support public clients", errors.ErrOAuthRegistrationRequired)
		}
		return TokenEndpointAuthMethodNone, nil
	}

	if requested == TokenEndpointAuthMethodNone {
		return "", fmt.Errorf("%w: confidential clients require client authentication", errors.ErrOAuthConfig)
	}

	// Validate a requested auth method.
	if requested != "" {
		if !supportsTokenAuthMethod(metadata, requested) {
			return "", fmt.Errorf("%w: provider does not support %s", errors.ErrOAuthRegistrationRequired, requested)
		}
		return requested, nil
	}

	// Pick the first supported auth method.
	for _, method := range []TokenEndpointAuthMethod{
		TokenEndpointAuthMethodBasic,
		TokenEndpointAuthMethodPost,
	} {
		if supportsTokenAuthMethod(metadata, method) {
			return method, nil
		}
	}

	return "", fmt.Errorf("%w: provider does not support confidential clients", errors.ErrOAuthRegistrationRequired)
}

// Chooses the requested dynamic-registration method or the strongest
// compatible advertised default.
func selectDynamicAuthMethod(
	metadata ProviderMetadata,
	requested TokenEndpointAuthMethod,
) (TokenEndpointAuthMethod, error) {
	// Validate the requested auth method.
	if requested != "" {
		if !supportsTokenAuthMethod(metadata, requested) {
			return "", fmt.Errorf("%w: provider does not support %s", errors.ErrOAuthDynamicRegistration, requested)
		}
		return requested, nil
	}

	// Select the strongest compatible advertised default.
	for _, method := range []TokenEndpointAuthMethod{
		TokenEndpointAuthMethodBasic,
		TokenEndpointAuthMethodPost,
		TokenEndpointAuthMethodNone,
	} {
		if supportsTokenAuthMethod(metadata, method) {
			return method, nil
		}
	}

	return "", fmt.Errorf("%w: provider advertises no supported token authentication method", errors.ErrOAuthDynamicRegistration)
}

// Treats omitted provider metadata as permissive while honoring advertised
// token authentication methods when present.
func supportsTokenAuthMethod(metadata ProviderMetadata, method TokenEndpointAuthMethod) bool {
	return len(metadata.TokenEndpointAuthMethodsSupported) == 0 ||
		slices.Contains(metadata.TokenEndpointAuthMethodsSupported, string(method))
}

// Produces a stable, duplicate-free scope list for persistence comparisons.
func normalizeScopes(scopes []string) []string {
	unique := make(map[string]struct{}, len(scopes))
	for _, scope := range scopes {
		if scope = strings.TrimSpace(scope); scope != "" {
			unique[scope] = struct{}{}
		}
	}
	if len(unique) == 0 {
		return nil
	}
	normalized := make([]string, 0, len(unique))
	for scope := range unique {
		normalized = append(normalized, scope)
	}
	sort.Strings(normalized)
	return normalized
}
