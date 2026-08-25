package oauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/oauth/internal"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
)

// Performs dynamic registration against the provider's advertised endpoint
// and returns the newly issued client application.
func registerClient(
	ctx context.Context,
	client *http.Client,
	metadata ProviderMetadata,
	config ClientConfig,
	grantType types.GrantType,
	authMethod types.TokenEndpointAuthMethod,
) (internal.DynamicRegistrationResponse, error) {
	if metadata.RegistrationEndpoint == "" {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf(
			"%w: provider does not advertise dynamic registration",
			errors.ErrOAuthRegistrationRequired,
		)
	}
	if client == nil {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf(
			"%w: HTTP client is required",
			errors.ErrOAuthDynamicRegistration,
		)
	}

	if authMethod == "" {
		authMethod = TokenEndpointAuthMethodBasic
	}

	payload, err := json.Marshal(internal.DynamicRegistrationRequest{
		RedirectURIs:            []string{config.RedirectURL},
		GrantTypes:              []string{string(grantType)},
		ResponseTypes:           []string{"code"},
		TokenEndpointAuthMethod: string(authMethod),
	})
	if err != nil {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf("%w: %w", errors.ErrOAuthDynamicRegistration, err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		metadata.RegistrationEndpoint,
		bytes.NewReader(payload),
	)
	if err != nil {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf("%w: %w", errors.ErrOAuthDynamicRegistration, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf("%w: %w", errors.ErrOAuthDynamicRegistration, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		if resp.StatusCode >= http.StatusBadRequest && resp.StatusCode < http.StatusInternalServerError {
			return internal.DynamicRegistrationResponse{}, fmt.Errorf(
				"%w: dynamic registration rejected with status %s",
				errors.ErrOAuthRegistrationRequired,
				resp.Status,
			)
		}
		return internal.DynamicRegistrationResponse{}, fmt.Errorf(
			"%w: failed with status %s",
			errors.ErrOAuthDynamicRegistration,
			resp.Status,
		)
	}

	var result internal.DynamicRegistrationResponse
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf("%w: %w", errors.ErrOAuthDynamicRegistration, err)
	}
	if result.ClientID == "" {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf("%w: returned no client_id", errors.ErrOAuthDynamicRegistration)
	}

	return result, nil
}
