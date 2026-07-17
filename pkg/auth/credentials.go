package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
)

var (
	ErrCredentialsNil         = errors.New("credentials is nil")
	ErrWrongAuthType          = errors.New("wrong auth type")
	ErrMissingCredentialValue = errors.New("one or more credential values are missing")
)

// Credentials is a union of all the possible credential types.
// TODO: specify workload identity provider credentials.
// SECURITY NOTE: The credentials are stored and exported in plain text!
type Credentials struct {
	Type AuthType `json:"type" yaml:"type" msg:"type"`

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

// ===========================================================================
// Normalization and validation
// ===========================================================================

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
		return errors.ValidationError(err, errors.MissingField("credentials"))
	}

	c.Normalize()

	// Allow unknown/empty credentials for optional embedding contexts (e.g. config
	// structs). API handlers should call ValidateFor("credentials") when the
	// payload must be explicit and typed.
	if c.Type == AuthTypeUnknown && c.Zero() {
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
		return errors.ValidationError(err, errors.MissingField(field))
	}

	c.Normalize()

	if c.Type == AuthTypeUnknown {
		return errors.ValidationError(err, errors.IncorrectField("type", "must be a supported auth type"))
	}

	switch c.Type {
	case AuthTypeAPIKey:
		if c.APIKey == "" {
			err = errors.ValidationError(err, errors.MissingField("api_key"))
		}
	case AuthTypeToken:
		if c.Token == "" {
			err = errors.ValidationError(err, errors.MissingField("token"))
		}
	case AuthTypeBasic:
		if c.Username == "" {
			err = errors.ValidationError(err, errors.MissingField("username"))
		}
		if c.Password == "" {
			err = errors.ValidationError(err, errors.MissingField("password"))
		}
	case AuthTypeOAuth2Client:
		if c.ClientID == "" {
			err = errors.ValidationError(err, errors.MissingField("client_id"))
		}
		if c.ClientSecret == "" {
			err = errors.ValidationError(err, errors.MissingField("client_secret"))
		}
	case AuthTypeOAuth2Refresh:
		if c.RefreshToken == "" {
			err = errors.ValidationError(err, errors.MissingField("refresh_token"))
		}
	case AuthTypeOpenAIOrganization:
		if c.Organization == "" {
			err = errors.ValidationError(err, errors.MissingField("organization"))
		}
		if c.Project == "" {
			err = errors.ValidationError(err, errors.MissingField("project"))
		}
	default:
		err = errors.ValidationError(err, errors.IncorrectField("type", "must be a supported auth type"))
	}

	return err
}

// ===========================================================================
// Zero and Clear
// ===========================================================================

// Zero returns true if all the credential values are empty.
func (c *Credentials) Zero() bool {
	return c.APIKey == "" &&
		c.Organization == "" &&
		c.Project == "" &&
		c.Token == "" &&
		c.Username == "" &&
		c.Password == "" &&
		c.ClientID == "" &&
		c.ClientSecret == "" &&
		c.RefreshToken == ""
}

// Clears the credentials to a zero state.
func (c *Credentials) Clear() {
	*c = Credentials{}
}

// ===========================================================================
// Setters and getters
// ===========================================================================

// Converts a [Credentials] type to a horizon [client.CredentialsType].
func (c *Credentials) CredentialsType() client.CredentialsType {
	switch c.Type {
	case AuthTypeAPIKey:
		return client.CredentialsTypeAPIKey
	case AuthTypeToken:
		return client.CredentialsTypeToken
	case AuthTypeBasic:
		return client.CredentialsTypeBasic
	case AuthTypeOAuth2Client:
		return client.CredentialsTypeOAuth2Client
	case AuthTypeOAuth2Refresh:
		return client.CredentialsTypeOAuth2Refresh
	case AuthTypeOpenAIOrganization:
		return client.CredentialsTypeOpenAIOrganization
	default:
		return client.CredentialsTypeUnknown
	}
}

// Sets the API key, unsetting the other credential types.
func (c *Credentials) SetAPIKey(key string) {
	c.Clear()
	c.Type = AuthTypeAPIKey
	c.APIKey = key
}

// Returns the API key if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetAPIKey() (string, error) {
	if c == nil {
		return "", ErrCredentialsNil
	}
	if c.Type != AuthTypeAPIKey {
		return "", ErrWrongAuthType
	}
	if c.APIKey == "" {
		return "", ErrMissingCredentialValue
	}
	return c.APIKey, nil
}

// Sets the token, unsetting the other credential types.
func (c *Credentials) SetToken(token string) {
	c.Clear()
	c.Type = AuthTypeToken
	c.Token = token
}

// Returns the token if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetToken() (string, error) {
	if c == nil {
		return "", ErrCredentialsNil
	}
	if c.Type != AuthTypeToken {
		return "", ErrWrongAuthType
	}
	if c.Token == "" {
		return "", ErrMissingCredentialValue
	}
	return c.Token, nil
}

// Sets the username and password, unsetting the other credential types.
func (c *Credentials) SetBasicAuth(username, password string) {
	c.Clear()
	c.Type = AuthTypeBasic
	c.Username = username
	c.Password = password
}

// Returns the username and password if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetBasicAuth() (username, password string, err error) {
	if c == nil {
		return "", "", ErrCredentialsNil
	}
	if c.Type != AuthTypeBasic {
		return "", "", ErrWrongAuthType
	}
	if c.Username == "" || c.Password == "" {
		return "", "", ErrMissingCredentialValue
	}
	return c.Username, c.Password, nil
}

// Sets the client ID and secret, unsetting the other credential types.
func (c *Credentials) SetOAuth2Client(clientID, clientSecret string) {
	c.Clear()
	c.Type = AuthTypeOAuth2Client
	c.ClientID = clientID
	c.ClientSecret = clientSecret
}

// Returns the client ID and secret if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetOAuth2Client() (clientID, clientSecret string, err error) {
	if c == nil {
		return "", "", ErrCredentialsNil
	}
	if c.Type != AuthTypeOAuth2Client {
		return "", "", ErrWrongAuthType
	}
	if c.ClientID == "" || c.ClientSecret == "" {
		return "", "", ErrMissingCredentialValue
	}
	return c.ClientID, c.ClientSecret, nil
}

// Sets the refresh token, unsetting the other credential types.
func (c *Credentials) SetOAuth2Refresh(refreshToken string) {
	c.Clear()
	c.Type = AuthTypeOAuth2Refresh
	c.RefreshToken = refreshToken
}

// Returns the refresh token if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetOAuth2Refresh() (string, error) {
	if c == nil {
		return "", ErrCredentialsNil
	}
	if c.Type != AuthTypeOAuth2Refresh {
		return "", ErrWrongAuthType
	}
	if c.RefreshToken == "" {
		return "", ErrMissingCredentialValue
	}
	return c.RefreshToken, nil
}

// Sets the organization and project, unsetting the other credential types.
func (c *Credentials) SetOpenAIOrganization(organization, project string) {
	c.Clear()
	c.Type = AuthTypeOpenAIOrganization
	c.Organization = organization
	c.Project = project
}

// Returns the organization and project if the Credentials type matches, or an error otherwise.
func (c *Credentials) GetOpenAIOrganization() (organization, project string, err error) {
	if c == nil {
		return "", "", ErrCredentialsNil
	}
	if c.Type != AuthTypeOpenAIOrganization {
		return "", "", ErrWrongAuthType
	}
	if c.Organization == "" || c.Project == "" {
		return "", "", ErrMissingCredentialValue
	}
	return c.Organization, c.Project, nil
}

// ===========================================================================
// Serialization and deserialization
// ===========================================================================

func (c *Credentials) MarshalJSONTo(w io.Writer) error {
	return json.NewEncoder(w).Encode(c)
}

func (c *Credentials) UnmarshalJSONFrom(r io.Reader) error {
	return json.NewDecoder(r).Decode(c)
}

func (c *Credentials) MarshalJSON() ([]byte, error) {
	out := bytes.NewBuffer(nil)
	if err := c.MarshalJSONTo(out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func (c *Credentials) UnmarshalJSON(data []byte) error {
	return c.UnmarshalJSONFrom(bytes.NewReader(data))
}
