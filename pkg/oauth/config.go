package oauth

import storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"

//=============================================================================
// Types
//=============================================================================

// RegistrationType identifies how an OIDC client registration was obtained.
type RegistrationType = storeoauth.RegistrationType

const (
	RegistrationTypeUnknown = storeoauth.RegistrationTypeUnknown
	RegistrationTypeManual  = storeoauth.RegistrationTypeManual
	RegistrationTypeDynamic = storeoauth.RegistrationTypeDynamic
)

// ClientConfig configures an OIDC client registration.
type ClientConfig struct {
	Issuer       string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
	Registration RegistrationType
}

// AuthorizationOptions controls one authorization request.
type AuthorizationOptions struct {
	Resource string
	Scopes   []string
}
