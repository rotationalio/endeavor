package mcp

import (
	"context"
	"fmt"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Connects with the persisted authentication method. Unknown and anonymous
// integrations receive one probe before their authentication method is known.
func (g *Gateway) discoverCatalog(ctx context.Context, integration *models.Integration) (*catalog.Snapshot, error) {
	protected, snapshot, discoverErr, err := g.probeProtectedResource(ctx, integration)
	if err != nil {
		return nil, err
	}
	if protected == nil {
		return snapshot, discoverErr
	}
	if g.oauth == nil {
		return nil, ErrOAuthUnavailable
	}
	configErr := g.configureOAuth(ctx, integration, protected, nil)
	if configErr != nil && oauth.ActionFor(configErr) != oauth.ActionRegistration {
		return nil, configErr
	}

	if err := g.storage.SetIntegrationAuthType(ctx, integration.ID, auth.TypeOAuth2Token); err != nil {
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
	integration, err := g.storage.RetrieveIntegration(ctx, integrationID)
	if err != nil {
		return err
	}

	probeIntegration := *integration
	probeIntegration.AuthType = auth.TypeUnknown
	protected, _, discoverErr, err := g.probeProtectedResource(ctx, &probeIntegration)
	if err != nil {
		return err
	}

	if protected == nil {
		if discoverErr == nil {
			return fmt.Errorf("%w: integration does not advertise OAuth", ErrOAuthMetadataMissing)
		}
		return fmt.Errorf("%w: %w", ErrOAuthMetadataMissing, discoverErr)
	}

	if err = g.configureOAuth(ctx, integration, protected, credentials); err != nil {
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
		return nil, nil, nil, err
	}

	snapshot, discoverErr = client.DiscoverCatalog(ctx)
	if discoverErr == nil {
		return nil, snapshot, nil, nil
	}

	var found bool
	protected, found, err = probe.Challenge(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	if !found {
		return nil, nil, discoverErr, nil
	}
	return protected, nil, discoverErr, nil
}
