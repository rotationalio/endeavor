package clients

import (
	"net/url"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

type ClientConfig struct {
	ID   ulid.ULID       `json:"id"`
	Type enum.ClientType `json:"client_type"`

	// enum.ClientTypeMCP
	MCP *MCPClientConfig `json:"mcp"`

	// enum.ClientTypeInference
	Inference *InferenceClientConfig `json:"inference"`
}

type MCPClientConfig struct {
	Name     string  `json:"name"`
	Endpoint url.URL `json:"endpoint"`
}

type InferenceClientConfig struct {
	Name        string      `json:"name"`
	Endpoint    url.URL     `json:"endpoint"`
	LLM         LLM         `json:"llm"`
	Credentials Credentials `json:"credentials,omitempty"`
}

type LLM struct {
	Slug        string         `json:"slug"`
	ModelParams map[string]any `json:"model_params,omitempty"`
}

type Credentials struct {
	Type enum.CredentialsType `json:"type"`

	// enum.CredentialsTypeAPIKey
	APIKey string `json:"api_key"`

	// enum.CredentialsTypeToken
	Token string `json:"token"`

	// enum.CredentialsTypeBasic
	Username string `json:"username"`
	Password string `json:"password"`

	// enum.CredentialsTypeOAuth2Client
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`

	// enum.CredentialsTypeOAuth2Refresh
	RefreshToken string `json:"refresh_token"`
}
