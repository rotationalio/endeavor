package oauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	endeavorhttp "go.rtnl.ai/endeavor/pkg/http"
	"go.rtnl.ai/endeavor/pkg/oauth/internal"
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
)

// registerClient performs dynamic client registration against the provider's
// advertised endpoint and returns the newly issued client application.
func registerClient(
	ctx context.Context,
	metadata ProviderMetadata,
	config ClientConfig,
	grantType types.GrantType,
	authMethod types.TokenEndpointAuthMethod,
) (internal.DynamicRegistrationResponse, error) {
	if metadata.RegistrationEndpoint == "" {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf("OAuth provider does not advertise dynamic registration")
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
		return internal.DynamicRegistrationResponse{}, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		metadata.RegistrationEndpoint,
		bytes.NewReader(payload),
	)
	if err != nil {
		return internal.DynamicRegistrationResponse{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := endeavorhttp.DefaultClient.Do(req)
	if err != nil {
		return internal.DynamicRegistrationResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return internal.DynamicRegistrationResponse{}, fmt.Errorf(
			"OAuth dynamic registration failed with status %s: %s",
			resp.Status,
			strings.TrimSpace(string(body)),
		)
	}

	var result internal.DynamicRegistrationResponse
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return internal.DynamicRegistrationResponse{}, err
	}
	if result.ClientID == "" {
		return internal.DynamicRegistrationResponse{}, fmt.Errorf("OAuth dynamic registration returned no client_id")
	}

	return result, nil
}
