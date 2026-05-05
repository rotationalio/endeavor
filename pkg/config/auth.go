package config

import (
	"net/url"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
)

// AuthConfig specifies the configuration for authenticating web UI requests
type AuthConfig struct {
	QuarterdeckURL string `split_words:"true" default:"http://localhost:8888" desc:"the base authentication endpoint for quarterdeck"`
	Audience       string `default:"http://localhost:8000" desc:"value for the aud jwt claim"`

	parsedQuarterdeckURL string
	quarterdeckBase      *url.URL
}

func (c *AuthConfig) Validate() (err error) {
	if c.QuarterdeckURL == "" {
		err = confire.Join(err, confire.Required("auth", "quarterdeckURL"))
	} else {
		baseURL, perr := url.Parse(c.QuarterdeckURL)
		if perr != nil {
			err = confire.Join(err, confire.Invalid("auth", "quarterdeckURL", "could not parse url: %v", perr))
		} else {
			if baseURL.Host == "" || baseURL.Path != "" {
				err = confire.Join(err, confire.Invalid("auth", "quarterdeckURL", "must be a valid URL with host and path"))
			}
		}
	}

	if c.Audience == "" {
		err = confire.Join(err, confire.Required("auth", "audience"))
	} else {
		if audURL, perr := url.Parse(c.Audience); perr != nil || audURL.Host == "" {
			err = confire.Join(err, confire.Invalid("auth", "audience", "must be a valid URL"))
		}
	}

	return err
}

// baseURL parses the QuarterdeckURL and caches the result. If QuarterdeckURL changes,
// the cached result is invalidated and a new parse is performed.
func (c *AuthConfig) baseURL() *url.URL {
	if c.QuarterdeckURL == c.parsedQuarterdeckURL {
		return c.quarterdeckBase
	}
	c.parsedQuarterdeckURL = c.QuarterdeckURL

	baseURL, err := url.Parse(c.QuarterdeckURL)
	if err != nil {
		c.quarterdeckBase = nil
		return nil
	}

	if baseURL.Host == "" || baseURL.Path != "" {
		c.quarterdeckBase = nil
		return nil
	}

	c.quarterdeckBase = baseURL
	return c.quarterdeckBase
}

func (c *AuthConfig) ProxyURL() *url.URL {
	baseURL := c.baseURL()
	if baseURL == nil {
		return nil
	}

	return &url.URL{
		Scheme: baseURL.Scheme,
		Host:   baseURL.Host,
	}
}

func (c *AuthConfig) ConfigURL() string {
	baseURL := c.baseURL()
	if baseURL == nil {
		return ""
	}

	return baseURL.ResolveReference(&url.URL{
		Path: "/.well-known/openid-configuration",
	}).String()
}

func (c *AuthConfig) PrepareLoginURL() *url.URL {
	baseURL := c.baseURL()
	if baseURL == nil {
		return nil
	}

	return baseURL.ResolveReference(&url.URL{
		Path: "/v1/login",
	})
}

func (c *AuthConfig) LogoutURL() string {
	baseURL := c.baseURL()
	if baseURL == nil {
		return ""
	}

	return baseURL.ResolveReference(&url.URL{
		Path: "/logout",
	}).String()
}

func (c *AuthConfig) ProbeURL() string {
	baseURL := c.baseURL()
	if baseURL == nil {
		return ""
	}

	return baseURL.ResolveReference(&url.URL{
		Path: "/readyz",
	}).String()
}

func (c AuthConfig) Options() (opts []quarterdeck.Option) {
	loginURL, _ := url.Parse(c.Audience)
	endpoint := loginURL.ResolveReference(&url.URL{
		Path: "/login",
	})

	return []quarterdeck.Option{
		quarterdeck.WithLoginURL(*endpoint),
		quarterdeck.NoSync(),
		quarterdeck.NoRun(),
	}
}
