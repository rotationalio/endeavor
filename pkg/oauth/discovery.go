package oauth

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"go.rtnl.ai/endeavor/pkg/errors"
	endeavorhttp "go.rtnl.ai/endeavor/pkg/http"
	"go.rtnl.ai/endeavor/pkg/oauth/internal"
	"golang.org/x/oauth2"
)

// hashState produces the one-way state representation persisted for callback
// validation, so the raw browser state is never stored in the database.
func hashState(state string) []byte {
	sum := sha256.Sum256([]byte(state))
	return sum[:]
}

// discoverProvider prefers OIDC discovery through the CoreOS provider. Pure
// OAuth authorization servers use the small RFC 8414 fallback below.
func discoverProvider(ctx context.Context, issuer string) (ProviderMetadata, error) {
	// CoreOS OIDC discovery reads its HTTP client from the OAuth context key.
	// Attach Endeavor's client so discovery receives the same telemetry and
	// timeout behavior as token and resource requests.
	ctx = context.WithValue(ctx, oauth2.HTTPClient, endeavorhttp.DefaultClient)

	// Phase 1: use CoreOS discovery so OIDC providers receive the library's
	// issuer validation and endpoint handling.
	provider, oidcErr := oidc.NewProvider(ctx, issuer)
	if oidcErr == nil {
		endpoint := provider.Endpoint()

		metadata := ProviderMetadata{
			Issuer:                issuer,
			AuthorizationEndpoint: endpoint.AuthURL,
			TokenEndpoint:         endpoint.TokenURL,
		}

		var claims internal.OIDCDiscoveryClaims
		if claimsErr := provider.Claims(&claims); claimsErr == nil {
			metadata.RegistrationEndpoint = claims.RegistrationEndpoint
			metadata.GrantTypesSupported = claims.GrantTypesSupported
			metadata.TokenEndpointAuthMethodsSupported = claims.TokenEndpointAuthMethodsSupported
		}
		return metadata, nil
	}

	// Phase 2: use generic RFC 8414 metadata when the issuer is not an OIDC
	// provider. Both paths return the same provider metadata abstraction.
	metadataURL := strings.TrimRight(issuer, "/") + "/.well-known/oauth-authorization-server"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, metadataURL, nil)
	if err != nil {
		return ProviderMetadata{}, fmt.Errorf("%w: %w", errors.ErrOAuthDiscovery, err)
	}
	resp, err := endeavorhttp.DefaultClient.Do(req)
	if err != nil {
		return ProviderMetadata{}, fmt.Errorf("%w: OIDC discovery: %v; OAuth discovery: %w",
			errors.ErrOAuthDiscovery, oidcErr, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return ProviderMetadata{}, fmt.Errorf(
			"%w: OIDC discovery: %v; OAuth discovery returned %s",
			errors.ErrOAuthDiscovery,
			oidcErr,
			resp.Status,
		)
	}

	var claims internal.OIDCDiscoveryClaims
	if err = json.NewDecoder(resp.Body).Decode(&claims); err != nil {
		return ProviderMetadata{}, fmt.Errorf("%w: %w", errors.ErrOAuthDiscovery, err)
	}
	if claims.AuthorizationEndpoint == "" || claims.TokenEndpoint == "" {
		return ProviderMetadata{}, fmt.Errorf(
			"%w: OAuth metadata is missing authorization or token endpoint",
			errors.ErrOAuthDiscovery,
		)
	}
	return ProviderMetadata{
		Issuer:                            claims.Issuer,
		AuthorizationEndpoint:             claims.AuthorizationEndpoint,
		TokenEndpoint:                     claims.TokenEndpoint,
		RegistrationEndpoint:              claims.RegistrationEndpoint,
		GrantTypesSupported:               claims.GrantTypesSupported,
		TokenEndpointAuthMethodsSupported: claims.TokenEndpointAuthMethodsSupported,
	}, nil
}
