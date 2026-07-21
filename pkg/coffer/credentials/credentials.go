package credentials

import (
	"encoding/json"
	"strings"

	apperrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"gopkg.in/yaml.v3"
)

// Credentials is a union of all the possible credential types. The credentials
// are stored and exported in JSON using an internal map struct to protect
// the underlying values from modification.
type Credentials struct {
	typ          auth.AuthType
	apiKey       string
	organization string
	project      string
	token        string
	username     string
	password     string
	clientID     string
	clientSecret string
	refreshToken string
}

// Ensure we meet the horizon/client/auth.Credential interface.
var _ auth.Credential = (*Credentials)(nil)

// Type returns the credential auth type.
func (c *Credentials) Type() auth.AuthType {
	if c == nil {
		return auth.AuthTypeUnknown
	}
	return c.typ
}

// APIKey returns [Credentials] for API key auth.
func APIKey(apiKey string) *Credentials {
	return &Credentials{typ: auth.AuthTypeAPIKey, apiKey: apiKey}
}

// Token returns [Credentials] for bearer token auth.
func Token(token string) *Credentials {
	return &Credentials{typ: auth.AuthTypeToken, token: token}
}

// Basic returns [Credentials] for HTTP basic auth.
func Basic(username, password string) *Credentials {
	return &Credentials{typ: auth.AuthTypeBasic, username: username, password: password}
}

// OAuth2Client returns [Credentials] for OAuth2 client credentials.
func OAuth2Client(clientID, clientSecret string) *Credentials {
	return &Credentials{typ: auth.AuthTypeOAuth2Client, clientID: clientID, clientSecret: clientSecret}
}

// OAuth2Refresh returns [Credentials] for OAuth2 refresh token auth.
func OAuth2Refresh(refreshToken string) *Credentials {
	return &Credentials{typ: auth.AuthTypeOAuth2Refresh, refreshToken: refreshToken}
}

// OpenAIOrganization returns [Credentials] for OpenAI organization/project auth.
func OpenAIOrganization(apiKey, organization, project string) *Credentials {
	return &Credentials{
		typ:          auth.AuthTypeOpenAIOrganization,
		apiKey:       apiKey,
		organization: organization,
		project:      project,
	}
}

// MarshalJSON returns a mapping of the underlying credential data without exposing it to 
// external access or modification using an internal type. Only the values that are present
// are marshaled and all others excluded or ignored preserving the Union type properties.
func (c *Credentials) MarshalJSON() ([]byte, error) {
	if c == nil {
		return json.Marshal(nil)
	}
	return json.Marshal(c.jsonWire())
}

// UnmarshalJSON implements json.Unmarshaler.
func (c *Credentials) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*c = Credentials{}
		return nil
	}
	var w jsonWire
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	c.fromJSONWire(w)
	return nil
}

// MarshalYAML implements yaml.Marshaler.
func (c *Credentials) MarshalYAML() (any, error) {
	if c == nil {
		return nil, nil
	}
	return c.jsonWire(), nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (c *Credentials) UnmarshalYAML(value *yaml.Node) error {
	var w jsonWire
	if err := value.Decode(&w); err != nil {
		return err
	}
	c.fromJSONWire(w)
	return nil
}

type jsonWire struct {
	Type         auth.AuthType `json:"type" yaml:"type"`
	APIKey       string        `json:"api_key,omitempty" yaml:"apikey,omitempty"`
	Organization string        `json:"organization,omitempty" yaml:"organization,omitempty"`
	Project      string        `json:"project,omitempty" yaml:"project,omitempty"`
	Token        string        `json:"token,omitempty" yaml:"token,omitempty"`
	Username     string        `json:"username,omitempty" yaml:"username,omitempty"`
	Password     string        `json:"password,omitempty" yaml:"password,omitempty"`
	ClientID     string        `json:"client_id,omitempty" yaml:"clientID,omitempty"`
	ClientSecret string        `json:"client_secret,omitempty" yaml:"clientSecret,omitempty"`
	RefreshToken string        `json:"refresh_token,omitempty" yaml:"refreshToken,omitempty"`
}

func (c *Credentials) jsonWire() jsonWire {
	return jsonWire{
		Type:         c.typ,
		APIKey:       c.apiKey,
		Organization: c.organization,
		Project:      c.project,
		Token:        c.token,
		Username:     c.username,
		Password:     c.password,
		ClientID:     c.clientID,
		ClientSecret: c.clientSecret,
		RefreshToken: c.refreshToken,
	}
}

func (c *Credentials) fromJSONWire(w jsonWire) {
	c.typ = w.Type
	c.apiKey = w.APIKey
	c.organization = w.Organization
	c.project = w.Project
	c.token = w.Token
	c.username = w.Username
	c.password = w.Password
	c.clientID = w.ClientID
	c.clientSecret = w.ClientSecret
	c.refreshToken = w.RefreshToken
}

// Normalize trims user-controlled credential fields.
func (c *Credentials) Normalize() {
	if c == nil {
		return
	}

	c.apiKey = strings.TrimSpace(c.apiKey)
	c.organization = strings.TrimSpace(c.organization)
	c.project = strings.TrimSpace(c.project)
	c.token = strings.TrimSpace(c.token)
	c.username = strings.TrimSpace(c.username)
	c.password = strings.TrimSpace(c.password)
	c.clientID = strings.TrimSpace(c.clientID)
	c.clientSecret = strings.TrimSpace(c.clientSecret)
	c.refreshToken = strings.TrimSpace(c.refreshToken)
}

// Validate checks auth-type-specific credential requirements for the default
// credentials field name. If the Credentials are empty, no validation is
// performed.
func (c *Credentials) Validate() (err error) {
	if c == nil {
		return apperrors.ValidationError(err, apperrors.MissingField("credentials"))
	}

	if c.Zero() {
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

	if c.typ == auth.AuthTypeUnknown {
		return apperrors.ValidationError(err, apperrors.IncorrectField("type", "must be a supported auth type"))
	}

	switch c.typ {
	case auth.AuthTypeAPIKey:
		if c.apiKey == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("api_key"))
		}
	case auth.AuthTypeToken:
		if c.token == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("token"))
		}
	case auth.AuthTypeBasic:
		if c.username == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("username"))
		}
		if c.password == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("password"))
		}
	case auth.AuthTypeOAuth2Client:
		if c.clientID == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("client_id"))
		}
		if c.clientSecret == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("client_secret"))
		}
	case auth.AuthTypeOAuth2Refresh:
		if c.refreshToken == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("refresh_token"))
		}
	case auth.AuthTypeOpenAIOrganization:
		if c.organization == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("organization"))
		}
		if c.project == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("project"))
		}
	default:
		err = apperrors.ValidationError(err, apperrors.IncorrectField("type", "must be a supported auth type"))
	}

	return err
}

// Zero returns true if the normalized Credentials are empty.
func (c *Credentials) Zero() bool {
	c.Normalize()
	return c.typ == auth.AuthTypeUnknown &&
		c.apiKey == "" &&
		c.organization == "" &&
		c.project == "" &&
		c.token == "" &&
		c.username == "" &&
		c.password == "" &&
		c.clientID == "" &&
		c.clientSecret == "" &&
		c.refreshToken == ""
}

// APIKey returns the API key if the [Credentials.Type] matches
// [auth.AuthTypeAPIKey], and the API key is not empty, or an error otherwise.
func (c *Credentials) APIKey() (string, error) {
	if c == nil {
		return "", ErrNil
	}
	if c.typ != auth.AuthTypeAPIKey {
		return "", ErrWrongType
	}
	if c.apiKey == "" {
		return "", ErrMissingValue
	}
	return c.apiKey, nil
}

// Token returns the token if the [Credentials.Type] matches [auth.AuthTypeToken],
// and the token is not empty, or an error otherwise.
func (c *Credentials) Token() (string, error) {
	if c == nil {
		return "", ErrNil
	}
	if c.typ != auth.AuthTypeToken {
		return "", ErrWrongType
	}
	if c.token == "" {
		return "", ErrMissingValue
	}
	return c.token, nil
}

// Basic returns the username and password if the [Credentials.Type] matches
// [auth.AuthTypeBasic], and the username and password are not empty, or an error otherwise.
func (c *Credentials) Basic() (username, password string, err error) {
	if c == nil {
		return "", "", ErrNil
	}
	if c.typ != auth.AuthTypeBasic {
		return "", "", ErrWrongType
	}
	if c.username == "" || c.password == "" {
		return "", "", ErrMissingValue
	}
	return c.username, c.password, nil
}

// OAuth2Client returns the client ID and secret if the [Credentials.Type] matches
// [auth.AuthTypeOAuth2Client], and the client ID and secret are not empty, or an error otherwise.
func (c *Credentials) OAuth2Client() (clientID, clientSecret string, err error) {
	if c == nil {
		return "", "", ErrNil
	}
	if c.typ != auth.AuthTypeOAuth2Client {
		return "", "", ErrWrongType
	}
	if c.clientID == "" || c.clientSecret == "" {
		return "", "", ErrMissingValue
	}
	return c.clientID, c.clientSecret, nil
}

// OAuth2Refresh returns the refresh token if the [Credentials.Type] matches
// [auth.AuthTypeOAuth2Refresh], and the refresh token is not empty, or an error otherwise.
func (c *Credentials) OAuth2Refresh() (string, error) {
	if c == nil {
		return "", ErrNil
	}
	if c.typ != auth.AuthTypeOAuth2Refresh {
		return "", ErrWrongType
	}
	if c.refreshToken == "" {
		return "", ErrMissingValue
	}
	return c.refreshToken, nil
}

// OpenAIOrganization returns the API key, organization, and project if the
// [Credentials.Type] matches [auth.AuthTypeOpenAIOrganization], and the organization
// and project are not empty, and the API key is not empty, or an error otherwise.
func (c *Credentials) OpenAIOrganization() (apiKey, organization, project string, err error) {
	if c == nil {
		return "", "", "", ErrNil
	}
	if c.typ != auth.AuthTypeOpenAIOrganization {
		return "", "", "", ErrWrongType
	}
	if c.apiKey == "" || c.organization == "" || c.project == "" {
		return "", "", "", ErrMissingValue
	}
	return c.apiKey, c.organization, c.project, nil
}
