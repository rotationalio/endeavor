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
	oauthhttp "go.rtnl.ai/endeavor/pkg/oauth/http"
	"go.rtnl.ai/endeavor/pkg/oauth/internal"
	"golang.org/x/oauth2"
)

// hashState produces the one-way state representation persisted for callback
// validation, so the raw browser state is never stored in the database.
func hashState(state string) []byte {
	sum := sha256.Sum256([]byte(state))
	return sum[:]
}

// Prefers OIDC discovery through the CoreOS provider, with an RFC 8414
// fallback for pure OAuth authorization servers.
func discoverProvider(ctx context.Context, issuer string, policy oauthhttp.Policy, client *http.Client) (ProviderMetadata, error) {
	issuer = strings.TrimRight(strings.TrimSpace(issuer), "/")
	if client == nil {
		return ProviderMetadata{}, fmt.Errorf("%w: HTTP client is required", errors.ErrOAuthDiscovery)
	}
	if err := policy.Validate(issuer); err != nil {
		return ProviderMetadata{}, fmt.Errorf("%w: %w", errors.ErrOAuthDiscovery, err)
	}

	// CoreOS OIDC discovery reads its HTTP client from the OAuth context key.
	// Attach Endeavor's client so discovery receives the same telemetry and
	// timeout behavior as token and resource requests.
	ctx = context.WithValue(ctx, oauth2.HTTPClient, client)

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
		if err := validateProviderMetadata(policy, issuer, metadata); err != nil {
			return ProviderMetadata{}, err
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
	resp, err := client.Do(req)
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
	metadata := ProviderMetadata{
		Issuer:                            claims.Issuer,
		AuthorizationEndpoint:             claims.AuthorizationEndpoint,
		TokenEndpoint:                     claims.TokenEndpoint,
		RegistrationEndpoint:              claims.RegistrationEndpoint,
		GrantTypesSupported:               claims.GrantTypesSupported,
		TokenEndpointAuthMethodsSupported: claims.TokenEndpointAuthMethodsSupported,
	}
	if err := validateProviderMetadata(policy, issuer, metadata); err != nil {
		return ProviderMetadata{}, err
	}
	return metadata, nil
}

// Rejects mismatched issuers, incomplete documents, and endpoints outside the
// configured outbound policy before metadata is persisted.
func validateProviderMetadata(policy oauthhttp.Policy, issuer string, metadata ProviderMetadata) error {
	if strings.TrimRight(strings.TrimSpace(metadata.Issuer), "/") != issuer {
		return fmt.Errorf("%w: metadata issuer does not match requested issuer", errors.ErrOAuthDiscovery)
	}

	if metadata.AuthorizationEndpoint == "" || metadata.TokenEndpoint == "" {
		return fmt.Errorf("%w: metadata is missing authorization or token endpoint", errors.ErrOAuthDiscovery)
	}

	for _, endpoint := range []string{
		metadata.AuthorizationEndpoint,
		metadata.TokenEndpoint,
		metadata.RegistrationEndpoint,
	} {
		if endpoint == "" {
			continue
		}
		if err := policy.Validate(endpoint); err != nil {
			return fmt.Errorf("%w: invalid provider endpoint: %w", errors.ErrOAuthDiscovery, err)
		}
	}
	return nil
}
