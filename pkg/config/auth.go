package config

import (
	"net/url"
	"sync"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
)

// AuthConfig specifies the configuration for authenticating web UI requests
type AuthConfig struct {
	QuarterdeckURL           string `split_words:"true" default:"http://localhost:8888" desc:"the base authentication endpoint for quarterdeck"`
	QuarterdeckCSRFNamespace string `split_words:"true" default:"quarterdeck" desc:"the namespace Quarterdeck uses for its CSRF rejection header"`
	Audience                 string `default:"http://localhost:8000" desc:"value for the aud jwt claim"`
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

//============================================================================
// AuthConfig URL Methods and Cached Values
//============================================================================

// quarterdeckBaseCache maps QuarterdeckURL strings to parsed base URLs. Results
// are cached by URL string; invalid URLs are not cached.
var quarterdeckBaseCache sync.Map // string -> *url.URL

// baseURL returns the parsed QuarterdeckURL base.
func (c *AuthConfig) baseURL() *url.URL {
	key := c.QuarterdeckURL
	if key == "" {
		return nil
	}
	if v, ok := quarterdeckBaseCache.Load(key); ok {
		return v.(*url.URL)
	}

	baseURL, err := url.Parse(key)
	if err != nil {
		return nil
	}
	if baseURL.Host == "" || baseURL.Path != "" {
		return nil
	}

	if v, loaded := quarterdeckBaseCache.LoadOrStore(key, baseURL); loaded {
		return v.(*url.URL)
	}
	return baseURL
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

// CSRFErrorHeader returns the namespaced CSRF rejection header configured by Quarterdeck.
func (c AuthConfig) CSRFErrorHeader() string {
	return (CSRFConfig{Namespace: c.QuarterdeckCSRFNamespace}).ErrorHeader()
}

func (c *AuthConfig) Options() (opts []quarterdeck.Option) {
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
