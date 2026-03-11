package clients

import (
	"net/url"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

type ClientConfig struct {
	ID          ulid.ULID       `json:"id"`
	Type        enum.ClientType `json:"client_type"`
	Credentials *Credentials    `json:"credentials,omitempty"`

	// enum.ClientTypeMCP
	MCP *MCPClientConfig `json:"mcp,omitempty"`

	// enum.ClientTypeInference
	Inference *InferenceClientConfig `json:"inference,omitempty"`
}

type MCPClientConfig struct {
	Name     string  `json:"name"`
	Endpoint url.URL `json:"endpoint"`
}

type InferenceClientConfig struct {
	Name     string  `json:"name"`
	Endpoint url.URL `json:"endpoint"`
}

type Credentials struct {
	Type enum.CredentialsType `json:"type"`

	// enum.CredentialsTypeAPIKey
	APIKey string `json:"api_key,omitempty"`

	// enum.CredentialsTypeToken
	Token string `json:"token,omitempty"`

	// enum.CredentialsTypeBasic
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`

	// enum.CredentialsTypeOAuth2Client
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`

	// enum.CredentialsTypeOAuth2Refresh
	RefreshToken string `json:"refresh_token,omitempty"`
}
