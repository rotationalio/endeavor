package client

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

const DefaultTimeout = 128 * time.Second

// Config manages the configuration for a client (MCP, inference, etc.).
type Config struct {
	ID          ulid.ULID       `json:"id" yaml:"id" msg:"id"`                                                          // The ID of the client
	Type        enum.ClientType `json:"type" yaml:"type" msg:"type"`                                                    // The type of the client
	Name        string          `json:"name" yaml:"name" msg:"name"`                                                    // The name of the client
	Endpoint    string          `json:"endpoint" yaml:"endpoint" msg:"endpoint"`                                        // The endpoint URL of the client
	Credentials *Credentials    `json:"credentials,omitempty" yaml:"credentials,omitempty" msg:"credentials,omitempty"` // The optional credentials of the client
}

// Credentials is a union of all the possible credential types.
// TODO: specify workload identity provider credentials.
// SECURITY NOTE: The credentials are stored and exported in plain text!
type Credentials struct {
	Type enum.CredentialsType `json:"type" yaml:"type" msg:"type"`

	// enum.CredentialsTypeAPIKey
	APIKey string `json:"apikey,omitempty" yaml:"apikey,omitempty" msg:"apikey,omitempty"`

	// enum.CredentialsOpenAIOrganization
	Organization string `json:"organization,omitempty" yaml:"organization,omitempty" msg:"organization,omitempty"`
	Project      string `json:"project,omitempty" yaml:"project,omitempty" msg:"project,omitempty"`

	// enum.CredentialsTypeToken
	Token string `json:"token,omitempty" yaml:"token,omitempty" msg:"token,omitempty"`

	// enum.CredentialsTypeBasic
	Username string `json:"username,omitempty" yaml:"username,omitempty" msg:"username,omitempty"`
	Password string `json:"password,omitempty" yaml:"password,omitempty" msg:"password,omitempty"`

	// enum.CredentialsTypeOAuth2Client
	ClientID     string `json:"client_id,omitempty" yaml:"clientID,omitempty" msg:"clientID,omitempty"`
	ClientSecret string `json:"client_secret,omitempty" yaml:"clientSecret,omitempty" msg:"clientSecret,omitempty"`

	// enum.CredentialsTypeOAuth2Refresh
	RefreshToken string `json:"refresh_token,omitempty" yaml:"refreshToken,omitempty" msg:"refreshToken,omitempty"`
}
