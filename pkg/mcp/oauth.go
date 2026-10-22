package mcp

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/horizon/provider/auth"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// OAuthHTTPClientFactory creates an HTTP client backed by an integration's
// durable OAuth grant.
type OAuthHTTPClientFactory interface {
	HTTPClient(context.Context, oauth.Owner) (*http.Client, error)
}

// OAuthManager configures registrations and creates clients from durable grants.
type OAuthManager interface {
	OAuthHTTPClientFactory
	Configure(context.Context, oauth.Owner, oauth.ClientConfig) error
	NewProtectedResourceProbe(*http.Client) *oauth.ProtectedResourceProbe
}

// Connects with the persisted authentication method. Unknown and anonymous
// integrations receive one probe before their authentication method is known.
func (g *Gateway) discoverCatalog(ctx context.Context, integration *models.Integration) (*catalog.Snapshot, error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.gateway.discover_catalog")
	defer end("finished catalog discovery", nil)

	protected, snapshot, discoverErr, err := g.probeProtectedResource(ctx, integration)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.discover_catalog.probe_failed")
		return nil, err
	}
	if protected == nil {
		teltrace.AddSpanEvent(ctx, "mcp.discover_catalog.protected_nil")
		return snapshot, discoverErr
	}

	if g.oauth == nil {
		teltrace.AddSpanEvent(ctx, "mcp.discover_catalog.oauth_unavailable")
		return nil, ErrOAuthUnavailable
	}

	configErr := g.configureOAuth(ctx, integration, protected, nil)
	if configErr != nil && oauth.ActionFor(configErr) != oauth.ActionRegistration {
		teltrace.AddSpanEvent(ctx, "mcp.discover_catalog.configure_oauth_failed")
		return nil, configErr
	}

	if err := g.storage.SetIntegrationAuthType(ctx, integration.ID, auth.TypeOAuth2Token); err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.discover_catalog.integration_set_auth_type_failed")
		return nil, fmt.Errorf("mcp: set OAuth integration authentication type: %w", err)
	}

	// Dynamic-registration failures are returned after classification is
	// persisted so the caller can request manual registration.
	if configErr != nil {
		return nil, configErr
	}
	return nil, ErrOAuthRequired
}

// Configures an integration against provider details derived from its
// protected-resource challenge. Nil credentials select dynamic registration.
func (g *Gateway) configureIntegrationOAuth(ctx context.Context,
	integrationID ulid.ULID,
	credentials *oauth.ClientCredentials,
) error {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.gateway.configure_integration_oauth")
	defer end("finished oauth integration configuration", nil)

	integration, err := g.storage.RetrieveIntegration(ctx, integrationID)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.configure_integration_oauth.retrieve_integration_failed")
		return err
	}

	probeIntegration := *integration
	probeIntegration.AuthType = auth.TypeUnknown
	protected, _, discoverErr, err := g.probeProtectedResource(ctx, &probeIntegration)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.protected_resource_probe.probe_failed")
		return err
	}

	if protected == nil {
		if discoverErr == nil {
			return fmt.Errorf("%w: integration does not advertise OAuth", ErrOAuthMetadataMissing)
		}
		return fmt.Errorf("%w: %w", ErrOAuthMetadataMissing, discoverErr)
	}

	if err = g.configureOAuth(ctx, integration, protected, credentials); err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.configure_integration_oauth.configure_oauth_failed")
		return err
	}
	return g.storage.SetIntegrationAuthType(ctx, integration.ID, auth.TypeOAuth2Token)
}

// Applies provider-derived configuration with either dynamic registration or
// an explicit manual client identity.
func (g *Gateway) configureOAuth(
	ctx context.Context,
	integration *models.Integration,
	protected *oauth.ProtectedResource,
	credentials *oauth.ClientCredentials,
) error {
	registration := oauth.RegistrationTypeDynamic
	if credentials != nil {
		registration = oauth.RegistrationTypeManual
	}

	if g.oauth == nil {
		return ErrOAuthUnavailable
	}

	return g.oauth.Configure(ctx, oauth.Owner{
		Kind: oauth.OwnerKindIntegration,
		ID:   integration.ID,
	}, oauth.ClientConfig{
		Issuer:       protected.Issuer,
		Credentials:  credentials,
		RedirectURL:  g.redirectURL,
		Resource:     protected.Resource,
		Scopes:       append([]string(nil), protected.Scopes...),
		Registration: registration,
	})
}

// Runs one anonymous catalog request and returns any validated Bearer
// challenge without configuring a client.
func (g *Gateway) probeProtectedResource(
	ctx context.Context,
	integration *models.Integration,
) (protected *oauth.ProtectedResource, snapshot *catalog.Snapshot, discoverErr error, err error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "mcp.gateway.probe_protected_resource")
	defer end("finished protected resource probe", nil)

	connection := ConnectionConfig{
		IntegrationID: integration.ID,
		Endpoint:      integration.Endpoint.String,
	}

	httpClient, err := integrationHTTPClient(ctx, integration, g.oauth)
	if err != nil &&
		integration.AuthType != auth.TypeUnknown &&
		integration.AuthType != auth.TypeNone {
		// A known OAuth integration must not fall back to an anonymous probe
		// when its configured client cannot be created. In particular, a
		// missing access token means authorization is required, not that a new
		// OAuth client should be dynamically registered.
		return nil, nil, nil, err
	}

	if err == nil && integration.AuthType != auth.TypeUnknown && integration.AuthType != auth.TypeNone {
		client, clientErr := NewClient(ctx, connection, httpClient)
		if clientErr != nil {
			teltrace.AddSpanEvent(ctx, "mcp.protected_resource_probe.new_client_failed")
			return nil, nil, nil, clientErr
		}
		snapshot, discoverErr = client.DiscoverCatalog(ctx)
		return nil, snapshot, discoverErr, nil
	}

	probe := oauth.NewProtectedResourceProbe(http.DefaultClient)
	if g.oauth != nil {
		probe = g.oauth.NewProtectedResourceProbe(http.DefaultClient)
	}
	client, err := NewClient(ctx, connection, probe.Client())
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.protected_resource_probe.new_client_failed")
		return nil, nil, nil, err
	}

	snapshot, discoverErr = client.DiscoverCatalog(ctx)
	if discoverErr == nil {
		teltrace.AddSpanEvent(ctx, "mcp.protected_resource_probe.discover_catalog.success")
		return nil, snapshot, nil, nil
	}

	var found bool
	protected, found, err = probe.Challenge(ctx)
	if err != nil {
		teltrace.AddSpanEvent(ctx, "mcp.protected_resource_probe.challenge_failed")
		return nil, nil, nil, err
	}
	if !found {
		teltrace.AddSpanEvent(ctx, "mcp.protected_resource_probe.challenge_not_found")
		return nil, nil, discoverErr, nil
	}

	teltrace.AddSpanEvent(ctx, "mcp.protected_resource_probe.discover_catalog.failed")
	return protected, nil, discoverErr, nil
}

// integrationHTTPClient returns an OAuth-backed client for integrations with a
// durable grant and the default anonymous client for unprotected integrations.
func integrationHTTPClient(ctx context.Context, integration *models.Integration, oauthFactory OAuthHTTPClientFactory) (*http.Client, error) {
	switch integration.AuthType {
	case auth.TypeOAuth2Client, auth.TypeOAuth2Token:
		if oauthFactory == nil {
			return nil, ErrOAuthUnavailable
		}

		client, err := oauthFactory.HTTPClient(ctx, oauth.Owner{
			Kind: oauth.OwnerKindIntegration,
			ID:   integration.ID,
		})
		if err != nil {
			mapped := mapOAuthError(err)
			errorCode := "oauth_failed"
			switch {
			case stderrors.Is(mapped, ErrOAuthRequired):
				errorCode = "authorization_required"
			case stderrors.Is(mapped, ErrRegistrationRequired):
				errorCode = "registration_required"
			}
			rlog.WarnAttrs(ctx, "MCP OAuth HTTP client unavailable",
				slog.String("integration_id", integration.ID.String()),
				slog.String("error_code", errorCode),
			)
			return nil, mapped
		}
		return client, nil
	default:
		return http.DefaultClient, nil
	}
}
