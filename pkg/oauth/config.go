package oauth

import "go.rtnl.ai/endeavor/pkg/store/oauth/types"

//=============================================================================
// Types
//=============================================================================

// RegistrationType identifies how an OIDC client registration was obtained.
type RegistrationType = types.RegistrationType

const (
	RegistrationTypeUnknown = types.RegistrationTypeUnknown
	RegistrationTypeManual  = types.RegistrationTypeManual
	RegistrationTypeDynamic = types.RegistrationTypeDynamic
)

// ClientConfig configures an OIDC client registration.
type ClientConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Resource     string
	Scopes       []string
	Registration RegistrationType
}

// AuthorizationOptions controls one authorization request.
type AuthorizationOptions struct {
	Resource    string
	RedirectURL string
	Scopes      []string
}
