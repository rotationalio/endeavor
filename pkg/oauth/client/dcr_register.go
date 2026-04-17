package client

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/oauth/client/internal/httpx"
	"go.rtnl.ai/x/rlog"
)

// --- Dynamic client registration (RFC 7591) ---

// DCRRequest is the JSON body for RFC 7591 client registration.
type DCRRequest struct {
	// RedirectURIs are allowed redirect_uri values for the authorization code flow; at least one is required for [RegisterWithDCR].
	RedirectURIs []string `json:"redirect_uris"`
	// ClientName is optional human-readable client_name sent to the AS.
	ClientName string `json:"client_name,omitempty"`
	// GrantTypes lists OAuth grant types to register (e.g. authorization_code).
	GrantTypes []string `json:"grant_types,omitempty"`
	// ResponseTypes lists OAuth response types to register (e.g. code).
	ResponseTypes []string `json:"response_types,omitempty"`
	// TokenEndpointAuthMethod requests a specific token_endpoint_auth_method when the AS allows it.
	TokenEndpointAuthMethod string `json:"token_endpoint_auth_method,omitempty"`
}

type dcrResponse struct {
	ClientID                string   `json:"client_id"`
	ClientSecret            string   `json:"client_secret,omitempty"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method,omitempty"`
	ClientSecretExpiresAt   *int64   `json:"client_secret_expires_at,omitempty"`
	ClientIDIssuedAt        *int64   `json:"client_id_issued_at,omitempty"`
	RedirectURIs            []string `json:"redirect_uris,omitempty"`
	ClientName              string   `json:"client_name,omitempty"`
	GrantTypes              []string `json:"grant_types,omitempty"`
	ResponseTypes           []string `json:"response_types,omitempty"`
}

// RegisterWithDCR performs one dynamic client registration POST (RFC 7591).
func RegisterWithDCR(ctx context.Context, httpClient *http.Client, registrationEndpoint string, req DCRRequest) (out RegisteredApp, err error) {
	if registrationEndpoint == "" {
		return RegisteredApp{}, ErrRegistrationEndpointEmpty
	}
	if len(req.RedirectURIs) == 0 {
		return RegisteredApp{}, ErrRedirectURIsRequiredForDCR
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	var resp *dcrResponse
	resp, err = httpx.Post[dcrResponse](ctx, httpClient, registrationEndpoint, req,
		ErrOAuthRegistrationResponseTooLarge,
		ErrOAuthRegistrationFailed,
		ErrDecodeOAuthRegistrationResponse,
	)
	if err != nil {
		return RegisteredApp{}, errors.Join(ErrDCRRequestFailed, err)
	}
	if resp == nil || resp.ClientID == "" {
		return RegisteredApp{}, ErrRegistrationResponseMissingClientID
	}
	out = RegisteredApp{
		ClientID:                resp.ClientID,
		ClientSecret:            resp.ClientSecret,
		TokenEndpointAuthMethod: resp.TokenEndpointAuthMethod,
	}
	if resp.ClientSecretExpiresAt != nil {
		out.ClientSecretExpiresAtUnix = *resp.ClientSecretExpiresAt
	}
	hasSecret := out.ClientSecret != ""
	rlog.DebugAttrs(ctx, "oauth dcr succeeded",
		slog.String("client_id", out.ClientID),
		slog.Bool("has_client_secret", hasSecret),
		slog.String("token_endpoint_auth_method", out.TokenEndpointAuthMethod),
	)
	return out, nil
}
