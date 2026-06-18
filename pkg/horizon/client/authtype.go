package client

//go:generate enumify -names AuthTypeNames

// AuthType represents the kind of auth credentials used to authenticate a
// client.
type AuthType uint8

const (
	AuthTypeUnknown AuthType = iota
	AuthTypeAPIKey
	AuthTypeToken
	AuthTypeBasic
	AuthTypeOAuth2Client
	AuthTypeOAuth2Refresh
	AuthTypeOpenAIOrganization
	// TODO: other auth types
)

var authTypeNames = []string{
	"unknown",
	"api_key",
	"token",
	"basic",
	"oauth2_client",
	"oauth2_refresh",
	"oai_organization",
}
