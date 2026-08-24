package mcp

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/mcp/catalog"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// Connects with the persisted authentication method. Unknown and anonymous
// integrations receive one probe before their authentication method is known.
func (g *Gateway) discoverCatalog(ctx context.Context, integration *models.Integration) (*catalog.Snapshot, error) {
	connection := ConnectionConfig{
		IntegrationID: integration.ID,
		Endpoint:      integration.Endpoint.String,
	}
	httpClient, err := integrationHTTPClient(ctx, integration, g.oauth)
	if err != nil {
		return nil, err
	}

	if integration.AuthType != auth.TypeUnknown && integration.AuthType != auth.TypeNone {
		client, err := NewClient(ctx, connection, httpClient)
		if err != nil {
			return nil, err
		}
		return client.DiscoverCatalog(ctx)
	}

	probe := oauth.NewProtectedResourceProbe(httpClient)
	client, err := NewClient(ctx, connection, probe.Client())
	if err != nil {
		return nil, err
	}

	snapshot, discoverErr := client.DiscoverCatalog(ctx)
	if discoverErr == nil {
		return snapshot, nil
	}

	protected, found, err := probe.Challenge(ctx)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, discoverErr
	}
	if g.oauth == nil {
		return nil, ErrOAuthUnavailable
	}

	configErr := g.oauth.Configure(ctx, oauth.Owner{
		Kind: oauth.OwnerKindIntegration,
		ID:   integration.ID,
	}, oauth.ClientConfig{
		Issuer:       protected.Issuer,
		RedirectURL:  g.redirectURL,
		Resource:     protected.Resource,
		Scopes:       append([]string(nil), protected.Scopes...),
		Registration: oauth.RegistrationTypeDynamic,
	})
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
