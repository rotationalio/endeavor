package auth

//go:generate enumify -names typeNames

// Type represents the kind of auth credentials used to authenticate a
// client.
type Type uint8

const (
	TypeUnknown            Type = iota // unknown authentication type
	TypeNone                           // no authentication required
	TypeAPIKey                         // API key
	TypeToken                          // token
	TypeBasic                          // basic authentication
	TypeOAuth2Client                   // OAuth 2.0 client credentials
	TypeOAuth2Refresh                  // OAuth 2.0 refresh token
	TypeOpenAIOrganization             // OpenAI organization
)

var typeNames = []string{
	"unknown",
	"none",
	"api_key",
	"token",
	"basic",
	"oauth2_client",
	"oauth2_refresh",
	"oai_organization",
}
