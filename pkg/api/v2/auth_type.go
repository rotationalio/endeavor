package api

import (
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
)

//=============================================================================
// Auth Type Select
//=============================================================================

// AuthTypeSelect is a select option for an auth type.
type AuthTypeSelect struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

// The response for available auth-type select options.
type AuthTypeSelectList struct {
	AuthTypes []*AuthTypeSelect `json:"auth_types"`
}

// The auth types that are available for selection.
// NOTE: update this list when new auth types become available!
var AvailableAuthTypes = [6]auth.Type{
	// No unknown auth types here, only concrete auth types.
	auth.TypeAPIKey,
	auth.TypeToken,
	auth.TypeBasic,
	auth.TypeOAuth2Client,
	// TypeOAuth2Token is not available for user input; use the TypeOAuth2Client auth type instead.
	auth.TypeOpenAIOrganization,
	auth.TypeNone,
}

// Returns auth-type select options for a given [types.ProviderType].
func NewAuthTypeSelectListForProvider(providerType types.ProviderType) *AuthTypeSelectList {
	authTypes := providerType.SupportedAuthTypes()
	out := &AuthTypeSelectList{AuthTypes: make([]*AuthTypeSelect, 0, len(authTypes))}
	for _, authType := range authTypes {
		if authType == auth.TypeUnknown {
			continue
		}

		out.AuthTypes = append(out.AuthTypes, &AuthTypeSelect{
			Value: authType.String(),
			Name:  authType.String(),
		})
	}

	return out
}

//=============================================================================
// Auth Credential Options
//=============================================================================

// AuthCredentialOptions provides template data for auth credential inputs.
type AuthCredentialOptions struct {
	AuthType auth.Type
}

// Returns auth credential options for a given [auth.Type].
func AuthCredentialOptionsFor(authType auth.Type) *AuthCredentialOptions {
	return &AuthCredentialOptions{AuthType: authType}
}
