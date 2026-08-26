package oauth

import (
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"golang.org/x/oauth2"
)

//=============================================================================
// Types
//=============================================================================

// Grant type constants identify the OAuth token acquisition mechanism.
type GrantType = types.GrantType

const (
	GrantTypeUnknown           = types.GrantTypeUnknown
	GrantTypeAuthorizationCode = types.GrantTypeAuthorizationCode
)

// FlowKind identifies the kind of durable OAuth flow.
type FlowKind = types.FlowKind

// FlowKind constants identify the kind of durable OAuth flow.
const (
	FlowKindUnknown = types.FlowKindUnknown
	FlowKindCode    = types.FlowKindCode
)

// TokenEndpointAuthMethod identifies how a client authenticates to the token
// endpoint while preserving provider-extensible string values.
type TokenEndpointAuthMethod = types.TokenEndpointAuthMethod

// Token endpoint authentication method constants identify how the client
// authenticates to the authorization server's token endpoint.
const (
	TokenEndpointAuthMethodNone  = types.TokenEndpointAuthMethodNone
	TokenEndpointAuthMethodBasic = types.TokenEndpointAuthMethodBasic
	TokenEndpointAuthMethodPost  = types.TokenEndpointAuthMethodPost
)

// RegistrationType identifies how an OIDC client registration was obtained.
type RegistrationType = types.RegistrationType

const (
	RegistrationTypeUnknown = types.RegistrationTypeUnknown
	RegistrationTypeManual  = types.RegistrationTypeManual
	RegistrationTypeDynamic = types.RegistrationTypeDynamic
)

// ProviderMetadata contains the authorization-server endpoints and protocol
// capabilities needed by the OAuth client. OIDC discovery is the first
// implementation; the shape also supports pure OAuth metadata later.
type ProviderMetadata struct {
	Issuer                            string
	AuthorizationEndpoint             string
	TokenEndpoint                     string
	RegistrationEndpoint              string
	GrantTypesSupported               []string
	TokenEndpointAuthMethodsSupported []string
}

// Endpoint converts provider metadata into an oauth2 endpoint configuration.
func (m ProviderMetadata) Endpoint(authMethod TokenEndpointAuthMethod) oauth2.Endpoint {
	endpoint := oauth2.Endpoint{
		AuthURL:  m.AuthorizationEndpoint,
		TokenURL: m.TokenEndpoint,
	}
	switch authMethod {
	case TokenEndpointAuthMethodNone, TokenEndpointAuthMethodPost:
		endpoint.AuthStyle = oauth2.AuthStyleInParams
	case TokenEndpointAuthMethodBasic:
		endpoint.AuthStyle = oauth2.AuthStyleInHeader
	default:
		endpoint.AuthStyle = oauth2.AuthStyleAutoDetect
	}
	return endpoint
}

// Contains an explicitly supplied manual client identity. An empty secret
// configures a public client.
type ClientCredentials struct {
	ClientID     string
	ClientSecret string
}

// ClientConfig configures an OIDC client registration. Nil credentials retain
// an existing manual identity while a non-nil value replaces it.
type ClientConfig struct {
	Issuer                  string
	Credentials             *ClientCredentials
	RedirectURL             string
	Resource                string
	Scopes                  []string
	GrantType               GrantType
	TokenEndpointAuthMethod TokenEndpointAuthMethod
	Registration            RegistrationType
}

// AuthorizationOptions controls one authorization request.
type AuthorizationOptions struct {
	Resource    string
	RedirectURL string
	Scopes      []string
}
