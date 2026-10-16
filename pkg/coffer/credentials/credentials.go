package credentials

import (
	"go.rtnl.ai/horizon/provider/auth"
	"golang.org/x/oauth2"
)

// Credentials uses Horizon's credential representation directly, including its
// JSON format, so existing Coffer secrets require no conversion or migration.
type Credentials = auth.Credentials

// None returns credentials for unauthenticated access.
func None() *Credentials {
	return auth.NewNone()
}

// APIKey returns credentials for API key authentication.
func APIKey(apiKey string) *Credentials {
	return auth.NewAPIKey(apiKey)
}

// Token returns credentials for bearer token authentication.
func Token(token string) *Credentials {
	return auth.NewToken(token)
}

// Basic returns credentials for HTTP basic authentication.
func Basic(username, password string) *Credentials {
	return auth.NewBasic(username, password)
}

// OAuth2Client returns credentials for OAuth2 client authentication.
func OAuth2Client(clientID, clientSecret string) *Credentials {
	return auth.NewOAuth2Client(clientID, clientSecret)
}

// OAuth2Token returns credentials for a complete OAuth2 token.
func OAuth2Token(token *oauth2.Token) *Credentials {
	return auth.NewOAuth2Token(token)
}

// OpenAIOrganization returns credentials for OpenAI organization/project authentication.
func OpenAIOrganization(apiKey, organization, project string) *Credentials {
	return auth.NewOpenAIOrganization(apiKey, organization, project)
}
