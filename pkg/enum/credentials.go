package enum

//go:generate enumify -names credentialsTypeNames

// CredentialsType represents the kind of credentials used to authenticate a client.
type CredentialsType uint8

const (
	CredentialsTypeUnknown CredentialsType = iota
	CredentialsTypeAPIKey
	CredentialsTypeToken
	CredentialsTypeBasic
	CredentialsTypeOAuth2Client
	CredentialsTypeOAuth2Refresh
)

var credentialsTypeNames = []string{
	"unknown",
	"api_key",
	"token",
	"basic",
	"oauth2_client",
	"oauth2_refresh",
}
