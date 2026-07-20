package client

import (
	"strings"

	apperrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
)

// Credentials is a union of all the possible credential types.
// TODO: specify workload identity provider credentials.
// SECURITY NOTE: The credentials are stored and exported in plain text!
type Credentials struct {
	Type auth.AuthType `json:"type" yaml:"type" msg:"type"`

	// AuthTypeAPIKey
	APIKey string `json:"api_key,omitempty" yaml:"apikey,omitempty" msg:"apikey,omitempty"`

	// AuthTypeOpenAIOrganization
	Organization string `json:"organization,omitempty" yaml:"organization,omitempty" msg:"organization,omitempty"`
	Project      string `json:"project,omitempty" yaml:"project,omitempty" msg:"project,omitempty"`

	// AuthTypeToken
	Token string `json:"token,omitempty" yaml:"token,omitempty" msg:"token,omitempty"`

	// AuthTypeBasic
	Username string `json:"username,omitempty" yaml:"username,omitempty" msg:"username,omitempty"`
	Password string `json:"password,omitempty" yaml:"password,omitempty" msg:"password,omitempty"`

	// AuthTypeOAuth2Client
	ClientID     string `json:"client_id,omitempty" yaml:"clientID,omitempty" msg:"clientID,omitempty"`
	ClientSecret string `json:"client_secret,omitempty" yaml:"clientSecret,omitempty" msg:"clientSecret,omitempty"`

	// AuthTypeOAuth2Refresh
	RefreshToken string `json:"refresh_token,omitempty" yaml:"refreshToken,omitempty" msg:"refreshToken,omitempty"`
}

// Normalize trims user-controlled credential fields.
func (c *Credentials) Normalize() {
	if c == nil {
		return
	}

	c.APIKey = strings.TrimSpace(c.APIKey)
	c.Organization = strings.TrimSpace(c.Organization)
	c.Project = strings.TrimSpace(c.Project)
	c.Token = strings.TrimSpace(c.Token)
	c.Username = strings.TrimSpace(c.Username)
	c.Password = strings.TrimSpace(c.Password)
	c.ClientID = strings.TrimSpace(c.ClientID)
	c.ClientSecret = strings.TrimSpace(c.ClientSecret)
	c.RefreshToken = strings.TrimSpace(c.RefreshToken)
}

// Validate checks auth-type-specific credential requirements for the default
// credentials field name.
func (c *Credentials) Validate() (err error) {
	if c == nil {
		return apperrors.ValidationError(err, apperrors.MissingField("credentials"))
	}

	c.Normalize()

	// Allow unknown/empty credentials for optional embedding contexts (e.g. config
	// structs). API handlers should call ValidateFor("credentials") when the
	// payload must be explicit and typed.
	if c.Type == auth.AuthTypeUnknown && !c.hasValues() {
		return nil
	}

	return c.ValidateFor("credentials")
}

// ValidateFor checks auth-type-specific credential requirements for a given
// field path (e.g. "credentials", "provider.credentials", etc).
func (c *Credentials) ValidateFor(field string) (err error) {
	field = strings.TrimSpace(field)
	if field == "" {
		field = "credentials"
	}

	if c == nil {
		return apperrors.ValidationError(err, apperrors.MissingField(field))
	}

	c.Normalize()

	if c.Type == auth.AuthTypeUnknown {
		return apperrors.ValidationError(err, apperrors.IncorrectField("type", "must be a supported auth type"))
	}

	switch c.Type {
	case auth.AuthTypeAPIKey:
		if c.APIKey == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("api_key"))
		}
	case auth.AuthTypeToken:
		if c.Token == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("token"))
		}
	case auth.AuthTypeBasic:
		if c.Username == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("username"))
		}
		if c.Password == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("password"))
		}
	case auth.AuthTypeOAuth2Client:
		if c.ClientID == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("client_id"))
		}
		if c.ClientSecret == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("client_secret"))
		}
	case auth.AuthTypeOAuth2Refresh:
		if c.RefreshToken == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("refresh_token"))
		}
	case auth.AuthTypeOpenAIOrganization:
		if c.Organization == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("organization"))
		}
		if c.Project == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("project"))
		}
	default:
		err = apperrors.ValidationError(err, apperrors.IncorrectField("type", "must be a supported auth type"))
	}

	return err
}

func (c *Credentials) hasValues() bool {
	return c.APIKey != "" ||
		c.Organization != "" ||
		c.Project != "" ||
		c.Token != "" ||
		c.Username != "" ||
		c.Password != "" ||
		c.ClientID != "" ||
		c.ClientSecret != "" ||
		c.RefreshToken != ""
}

// GetAPIKey returns the API key credential if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetAPIKey() (string, error) {
	if c == nil {
		return "", ErrCredentialsNil
	}
	if c.Type != auth.AuthTypeAPIKey {
		return "", ErrWrongAuthType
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
	if c.Type != auth.AuthTypeToken {
		return "", ErrWrongAuthType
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
	if c.Type != auth.AuthTypeBasic {
		return "", "", ErrWrongAuthType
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
	if c.Type != auth.AuthTypeOAuth2Client {
		return "", "", ErrWrongAuthType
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
	if c.Type != auth.AuthTypeOAuth2Refresh {
		return "", ErrWrongAuthType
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
	if c.Type != auth.AuthTypeOpenAIOrganization {
		return "", "", ErrWrongAuthType
	}
	if c.Organization == "" || c.Project == "" {
		return "", "", ErrMissingCredentialValue
	}
	return c.Organization, c.Project, nil
}
