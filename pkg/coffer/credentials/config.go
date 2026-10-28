package credentials

import (
	"strings"
	"time"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/horizon/provider/auth"
)

// Config allows loading the credentials from an environment variable.
type Config struct {
	Type         string    `desc:"the type of credentials being described in the environment variables"`
	APIKey       string    `split_words:"false" desc:"required for api key authentication"`
	Organization string    `desc:"required for openai organization authentication"`
	Project      string    `desc:"required for openai organization authentication"`
	Token        string    `desc:"required for token authentication"`
	Username     string    `desc:"required for basic authentication"`
	Password     string    `desc:"required for basic authentication"`
	ClientID     string    `split_words:"true" desc:"required for oauth2 client authentication"`
	ClientSecret string    `split_words:"true" desc:"required for oauth2 client authentication"`
	AccessToken  string    `split_words:"true" desc:"required for oauth2 token authentication"`
	RefreshToken string    `split_words:"true" desc:"optional for oauth2 token authentication"`
	TokenType    string    `split_words:"true" desc:"optional for oauth2 token authentication"`
	Expiry       time.Time `split_words:"true" desc:"optional for oauth2 token authentication"`
}

func (c *Config) Credentials() *Credentials {
	return (*auth.CredentialsConfig)(c).Credentials()
}

// Returns confire validation errors for configuration via the environment.
func (c *Config) Validate(conf string) (err error) {
	// Empty credentials are valid.
	if c.IsZero() {
		return nil
	}

	var (
		perr     error
		authType auth.Type
	)

	if authType, perr = auth.ParseType(c.Type); perr != nil {
		err = confire.Join(err, confire.Invalid("", "type", perr.Error()))
	}

	switch authType {
	case auth.TypeNone:
		// Explicit no-auth credentials have no required secret fields.
	case auth.TypeAPIKey:
		if strings.TrimSpace(c.APIKey) == "" {
			err = confire.Join(err, confire.Required(conf, "apiKey"))
		}
	case auth.TypeToken:
		if strings.TrimSpace(c.Token) == "" {
			err = confire.Join(err, confire.Required(conf, "token"))
		}
	case auth.TypeBasic:
		if strings.TrimSpace(c.Username) == "" {
			err = confire.Join(err, confire.Required(conf, "username"))
		}
		if strings.TrimSpace(c.Password) == "" {
			err = confire.Join(err, confire.Required(conf, "password"))
		}
	case auth.TypeOAuth2Client:
		if strings.TrimSpace(c.ClientID) == "" {
			err = confire.Join(err, confire.Required(conf, "clientID"))
		}
		if strings.TrimSpace(c.ClientSecret) == "" {
			err = confire.Join(err, confire.Required(conf, "clientSecret"))
		}
	case auth.TypeOAuth2Token:
		if strings.TrimSpace(c.AccessToken) == "" {
			err = confire.Join(err, confire.Required(conf, "accessToken"))
		}
	case auth.TypeOpenAIOrganization:
		if strings.TrimSpace(c.APIKey) == "" {
			err = confire.Join(err, confire.Required(conf, "apiKey"))
		}
		if strings.TrimSpace(c.Organization) == "" {
			err = confire.Join(err, confire.Required(conf, "organization"))
		}
		if strings.TrimSpace(c.Project) == "" {
			err = confire.Join(err, confire.Required(conf, "project"))
		}
	default:
		err = confire.Join(err, confire.Invalid(conf, "type", "must be a supported auth type"))
	}

	return err
}

// IsZero returns true if the configuration is empty.
func (c *Config) IsZero() bool {
	return c.Type == "" &&
		c.APIKey == "" &&
		c.Organization == "" &&
		c.Project == "" &&
		c.Token == "" &&
		c.Username == "" &&
		c.Password == "" &&
		c.ClientID == "" &&
		c.ClientSecret == "" &&
		c.AccessToken == "" &&
		c.RefreshToken == "" &&
		c.TokenType == "" &&
		c.Expiry.IsZero()
}
