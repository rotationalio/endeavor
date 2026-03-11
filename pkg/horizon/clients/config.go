package clients

import (
	"net/url"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

type ClientConfig struct {
	ID          ulid.ULID       `json:"id"`                    // The ID of the client
	Type        enum.ClientType `json:"client_type"`           // The type of the client for the "tagged union"
	Credentials *Credentials    `json:"credentials,omitempty"` // The optionalcredentials of the client

	// enum.ClientTypeMCP
	MCP *MCPClientConfig `json:"mcp,omitempty"` // The MCP client configuration if the client is an MCP client

	// enum.ClientTypeInference
	Inference *InferenceClientConfig `json:"inference,omitempty"` // The inference client configuration if the client is an inference client
}

type MCPClientConfig struct {
	Name     string  `json:"name"`     // The name of the MCP client
	Endpoint url.URL `json:"endpoint"` // The endpoint of the MCP client
}

type InferenceClientConfig struct {
	Name     string  `json:"name"`     // The name of the inference client
	Endpoint url.URL `json:"endpoint"` // The endpoint of the inference client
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
