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

// GetAPIKey returns the API key credential if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetAPIKey() (string, error) {
	if c == nil {
		return "", ErrCredentialsNil
	}
	if c.Type != enum.CredentialsTypeAPIKey {
		return "", ErrWrongCredentialsType
	}
	if c.APIKey == "" {
		return "", ErrMissingCredentialValue
	}
	return c.APIKey, nil
}

// GetToken returns the token credential if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetToken() (string, error) {
	if c == nil {
		return "", ErrCredentialsNil
	}
	if c.Type != enum.CredentialsTypeToken {
		return "", ErrWrongCredentialsType
	}
	if c.Token == "" {
		return "", ErrMissingCredentialValue
	}
	return c.Token, nil
}

// GetBasicAuth returns the username and password if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetBasicAuth() (username, password string, err error) {
	if c == nil {
		return "", "", ErrCredentialsNil
	}
	if c.Type != enum.CredentialsTypeBasic {
		return "", "", ErrWrongCredentialsType
	}
	if c.Username == "" || c.Password == "" {
		return "", "", ErrMissingCredentialValue
	}
	return c.Username, c.Password, nil
}

// GetOAuth2Client returns the client ID and secret if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetOAuth2Client() (clientID, clientSecret string, err error) {
	if c == nil {
		return "", "", ErrCredentialsNil
	}
	if c.Type != enum.CredentialsTypeOAuth2Client {
		return "", "", ErrWrongCredentialsType
	}
	if c.ClientID == "" || c.ClientSecret == "" {
		return "", "", ErrMissingCredentialValue
	}
	return c.ClientID, c.ClientSecret, nil
}

// GetOAuth2Refresh returns the refresh token if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetOAuth2Refresh() (string, error) {
	if c == nil {
		return "", ErrCredentialsNil
	}
	if c.Type != enum.CredentialsTypeOAuth2Refresh {
		return "", ErrWrongCredentialsType
	}
	if c.RefreshToken == "" {
		return "", ErrMissingCredentialValue
	}
	return c.RefreshToken, nil
}

// GetOpenAIOrganization returns the organization and project if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetOpenAIOrganization() (organization, project string, err error) {
	if c == nil {
		return "", "", ErrCredentialsNil
	}
	if c.Type != enum.CredentialsTypeOpenAIOrganization {
		return "", "", ErrWrongCredentialsType
	}
	if c.Organization == "" || c.Project == "" {
		return "", "", ErrMissingCredentialValue
	}
	return c.Organization, c.Project, nil
}

// Error definitions for credential validation.
var (
	ErrCredentialsNil         = errorString("credentials is nil")
	ErrWrongCredentialsType   = errorString("wrong credentials type")
	ErrMissingCredentialValue = errorString("one or more credential values are missing")
)

// errorString is a trivial implementation of error.
type errorString string

func (e errorString) Error() string { return string(e) }
