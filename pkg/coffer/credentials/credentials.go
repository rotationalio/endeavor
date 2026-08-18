package credentials

import (
	"encoding/json"
	"strings"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials/internal"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"golang.org/x/oauth2"
	"gopkg.in/yaml.v3"
)

// Credentials is a union of all the possible credential types. The credentials
// are stored and exported in JSON using an internal map struct to protect
// the underlying values from modification.
type Credentials struct {
	// wire hides the internal details of the credentials from the public API
	// while allowing marshalling and unmarshaling to/from JSON and YAML.
	wire internal.CredentialsWire
}

var _ auth.Credential = (*Credentials)(nil)

//=============================================================================
// Constructors
//=============================================================================

// None returns [Credentials] for no authentication.
func None() *Credentials {
	return &Credentials{wire: internal.CredentialsWire{
		Type: auth.TypeNone,
	}}
}

// APIKey returns [Credentials] for API key auth.
func APIKey(apiKey string) *Credentials {
	return &Credentials{wire: internal.CredentialsWire{
		Type:   auth.TypeAPIKey,
		APIKey: apiKey,
	}}
}

// Token returns [Credentials] for bearer token auth.
func Token(token string) *Credentials {
	return &Credentials{wire: internal.CredentialsWire{
		Type:  auth.TypeToken,
		Token: token,
	}}
}

// Basic returns [Credentials] for HTTP basic auth.
func Basic(username, password string) *Credentials {
	return &Credentials{wire: internal.CredentialsWire{
		Type:     auth.TypeBasic,
		Username: username,
		Password: password,
	}}
}

// OAuth2Client returns [Credentials] for OAuth2 client credentials.
func OAuth2Client(clientID, clientSecret string) *Credentials {
	return &Credentials{wire: internal.CredentialsWire{
		Type:         auth.TypeOAuth2Client,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	}}
}

// OAuth2Token returns [Credentials] for a complete OAuth2 token.
func OAuth2Token(token *oauth2.Token) *Credentials {
	if token == nil {
		return &Credentials{}
	}
	return &Credentials{wire: internal.CredentialsWire{
		Type:         auth.TypeOAuth2Token,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
		Expiry:       token.Expiry,
	}}
}

// OpenAIOrganization returns [Credentials] for OpenAI organization/project auth.
func OpenAIOrganization(apiKey, organization, project string) *Credentials {
	return &Credentials{wire: internal.CredentialsWire{
		Type:         auth.TypeOpenAIOrganization,
		APIKey:       apiKey,
		Organization: organization,
		Project:      project,
	}}
}

//=============================================================================
// Serialization
//=============================================================================

// MarshalJSON returns a mapping of the underlying credential data without exposing it to
// external access or modification using an internal type. Only the values that are present
// are marshaled and all others excluded or ignored preserving the Union type properties.
func (c *Credentials) MarshalJSON() ([]byte, error) {
	if c == nil {
		return json.Marshal(nil)
	}
	return json.Marshal(c.wire)
}

// UnmarshalJSON implements json.Unmarshaler.
func (c *Credentials) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*c = Credentials{}
		return nil
	}
	return json.Unmarshal(data, &c.wire)
}

// MarshalYAML implements yaml.Marshaler.
func (c *Credentials) MarshalYAML() (any, error) {
	if c == nil {
		return nil, nil
	}
	return c.wire, nil
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (c *Credentials) UnmarshalYAML(value *yaml.Node) error {
	return value.Decode(&c.wire)
}

//=============================================================================
// Normalization
//=============================================================================

// Normalize trims user-controlled credential fields.
func (c *Credentials) Normalize() {
	if c == nil {
		return
	}

	w := &c.wire
	w.APIKey = strings.TrimSpace(w.APIKey)
	w.Organization = strings.TrimSpace(w.Organization)
	w.Project = strings.TrimSpace(w.Project)
	w.Token = strings.TrimSpace(w.Token)
	w.Username = strings.TrimSpace(w.Username)
	w.Password = strings.TrimSpace(w.Password)
	w.ClientID = strings.TrimSpace(w.ClientID)
	w.ClientSecret = strings.TrimSpace(w.ClientSecret)
	w.RefreshToken = strings.TrimSpace(w.RefreshToken)
	w.AccessToken = strings.TrimSpace(w.AccessToken)
	w.TokenType = strings.TrimSpace(w.TokenType)
}

//=============================================================================
// Validation
//=============================================================================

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

	w := &c.wire

	if w.Type == auth.TypeUnknown {
		return apperrors.ValidationError(err, apperrors.IncorrectField("type", "must be a supported auth type"))
	}

	switch w.Type {
	case auth.TypeAPIKey:
		if w.APIKey == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("api_key"))
		}
	case auth.TypeToken:
		if w.Token == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("token"))
		}
	case auth.TypeBasic:
		if w.Username == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("username"))
		}
		if w.Password == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("password"))
		}
	case auth.TypeOAuth2Client:
		if w.ClientID == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("client_id"))
		}
		if w.ClientSecret == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("client_secret"))
		}
	case auth.TypeOAuth2Token:
		if w.AccessToken == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("access_token"))
		}
	case auth.TypeOpenAIOrganization:
		if w.Organization == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("organization"))
		}
		if w.Project == "" {
			err = apperrors.ValidationError(err, apperrors.MissingField("project"))
		}
	default:
		err = apperrors.ValidationError(err, apperrors.IncorrectField("type", "must be a supported auth type"))
	}

	return err
}

//=============================================================================
// Type and predicates
//=============================================================================

// Type returns the credential auth type.
func (c *Credentials) Type() auth.Type {
	if c == nil {
		return auth.TypeUnknown
	}
	return c.wire.Type
}

// Zero returns true if the normalized Credentials are empty.
func (c *Credentials) Zero() bool {
	c.Normalize()
	w := &c.wire
	return w.Type == auth.TypeUnknown &&
		w.APIKey == "" &&
		w.Organization == "" &&
		w.Project == "" &&
		w.Token == "" &&
		w.Username == "" &&
		w.Password == "" &&
		w.ClientID == "" &&
		w.ClientSecret == "" &&
		w.AccessToken == "" &&
		w.RefreshToken == "" &&
		w.TokenType == "" &&
		w.Expiry.IsZero()
}

//=============================================================================
// Accessors
//=============================================================================

// None returns true if no authentication is required.
func (c *Credentials) None() bool {
	if c == nil {
		return false
	}
	return c.wire.Type == auth.TypeNone
}

// APIKey returns the API key if the [Credentials.Type] matches
// [auth.TypeAPIKey], and the API key is not empty, or an error otherwise.
func (c *Credentials) APIKey() (string, error) {
	if c == nil {
		return "", ErrNil
	}
	w := &c.wire
	if w.Type != auth.TypeAPIKey {
		return "", ErrWrongType
	}
	if w.APIKey == "" {
		return "", ErrMissingValue
	}
	return w.APIKey, nil
}

// Token returns the token if the [Credentials.Type] matches [auth.TypeToken],
// and the token is not empty, or an error otherwise.
func (c *Credentials) Token() (string, error) {
	if c == nil {
		return "", ErrNil
	}
	w := &c.wire
	if w.Type != auth.TypeToken {
		return "", ErrWrongType
	}
	if w.Token == "" {
		return "", ErrMissingValue
	}
	return w.Token, nil
}

// Basic returns the username and password if the [Credentials.Type] matches
// [auth.TypeBasic], and the username and password are not empty, or an error otherwise.
func (c *Credentials) Basic() (username, password string, err error) {
	if c == nil {
		return "", "", ErrNil
	}
	w := &c.wire
	if w.Type != auth.TypeBasic {
		return "", "", ErrWrongType
	}
	if w.Username == "" || w.Password == "" {
		return "", "", ErrMissingValue
	}
	return w.Username, w.Password, nil
}

// OAuth2Client returns the client ID and secret if the [Credentials.Type] matches
// [auth.TypeOAuth2Client], and the client ID and secret are not empty, or an error otherwise.
func (c *Credentials) OAuth2Client() (clientID, clientSecret string, err error) {
	if c == nil {
		return "", "", ErrNil
	}
	w := &c.wire
	if w.Type != auth.TypeOAuth2Client {
		return "", "", ErrWrongType
	}
	if w.ClientID == "" || w.ClientSecret == "" {
		return "", "", ErrMissingValue
	}
	return w.ClientID, w.ClientSecret, nil
}

// OAuth2Token returns the complete OAuth2 token if the credential has
// [auth.TypeOAuth2Token].
func (c *Credentials) OAuth2Token() (*oauth2.Token, error) {
	if c == nil {
		return nil, ErrNil
	}
	w := &c.wire
	if w.Type != auth.TypeOAuth2Token {
		return nil, ErrWrongType
	}
	if w.AccessToken == "" {
		return nil, ErrMissingValue
	}
	return &oauth2.Token{
		AccessToken:  w.AccessToken,
		RefreshToken: w.RefreshToken,
		TokenType:    w.TokenType,
		Expiry:       w.Expiry,
	}, nil
}

// OpenAIOrganization returns the API key, organization, and project if the
// [Credentials.Type] matches [auth.TypeOpenAIOrganization], and the organization
// and project are not empty, and the API key is not empty, or an error otherwise.
func (c *Credentials) OpenAIOrganization() (apiKey, organization, project string, err error) {
	if c == nil {
		return "", "", "", ErrNil
	}
	w := &c.wire
	if w.Type != auth.TypeOpenAIOrganization {
		return "", "", "", ErrWrongType
	}
	if w.APIKey == "" || w.Organization == "" || w.Project == "" {
		return "", "", "", ErrMissingValue
	}
	return w.APIKey, w.Organization, w.Project, nil
}
