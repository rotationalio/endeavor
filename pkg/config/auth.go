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
	baseURL        *url.URL
}

func (c *AuthConfig) Validate() (err error) {
	if c.QuarterdeckURL == "" {
		err = confire.Join(err, confire.Required("auth", "quarterdeckURL"))
	} else {
		var perr error
		if c.baseURL, perr = url.Parse(c.QuarterdeckURL); perr != nil {
			err = confire.Join(err, confire.Invalid("auth", "quarterdeckURL", "could not parse url: %v", perr))
		} else {
			if c.baseURL.Host == "" || c.baseURL.Path != "" {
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

func (c AuthConfig) ProxyURL() *url.URL {
	// This will only happen if the config is invalid; but will cause a 503 error
	// to be returned by the proxy rather than a panic.
	if c.baseURL == nil {
		return nil
	}

	// Create the Proxy URL to allow Quarterdeck to handle authentication requests.
	return &url.URL{
		Scheme: c.baseURL.Scheme,
		Host:   c.baseURL.Host,
	}
}

func (c AuthConfig) ConfigURL() string {
	return c.baseURL.ResolveReference(&url.URL{
		Path: "/.well-known/openid-configuration",
	}).String()
}

func (c AuthConfig) PrepareLoginURL() *url.URL {
	return c.baseURL.ResolveReference(&url.URL{
		Path: "/v1/login",
	})
}

func (c AuthConfig) LogoutURL() string {
	return c.baseURL.ResolveReference(&url.URL{
		Path: "/logout",
	}).String()
}

func (c AuthConfig) ProbeURL() string {
	return c.baseURL.ResolveReference(&url.URL{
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
