package client

//FIXME: remove this and just import from the pkg/auth package and we'll move that out later

type CredentialsType string

const (
	CredentialsTypeUnknown            CredentialsType = "unknown"
	CredentialsTypeAPIKey             CredentialsType = "api_key"
	CredentialsTypeToken              CredentialsType = "token"
	CredentialsTypeBasic              CredentialsType = "basic"
	CredentialsTypeOAuth2Client       CredentialsType = "oauth2_client"
	CredentialsTypeOAuth2Refresh      CredentialsType = "oauth2_refresh"
	CredentialsTypeOpenAIOrganization CredentialsType = "openai_organization"
)

type Credentials interface {
	CredentialsType() CredentialsType
	GetAPIKey() (key string, err error)
	GetToken() (token string, err error)
	GetBasicAuth() (username, password string, err error)
	GetOAuth2Client() (clientID, clientSecret string, err error)
	GetOAuth2Refresh() (refreshToken string, err error)
	GetOpenAIOrganization() (organization, project string, err error)

	MarshalJSON() ([]byte, error)
	UnmarshalJSON([]byte) error
}
