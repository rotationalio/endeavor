package auth

//go:generate enumify -names typeNames

// Type represents the kind of auth credentials used to authenticate a
// client.
type Type uint8

const (
	TypeUnknown Type = iota
	TypeAPIKey
	TypeToken
	TypeBasic
	TypeOAuth2Client
	TypeOAuth2Refresh
	TypeOpenAIOrganization
	// TODO: other auth types
)

var typeNames = []string{
	"unknown",
	"api_key",
	"token",
	"basic",
	"oauth2_client",
	"oauth2_refresh",
	"oai_organization",
}
