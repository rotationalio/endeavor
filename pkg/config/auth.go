package config

import (
	"net/url"
	"sync"

	"go.rtnl.ai/confire"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
)

// AuthConfig specifies the configuration for authenticating web UI requests
type AuthConfig struct {
	QuarterdeckURL string `split_words:"true" default:"http://localhost:8888" desc:"the base authentication endpoint for quarterdeck"`
	Audience       string `default:"http://localhost:8000" desc:"value for the aud jwt claim"`

	// Cached values for the base URL and parsed URL.
	baseMutex            sync.RWMutex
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
// the cached result is invalidated and a new parse is performed. Safe to use
// concurrently from multiple goroutines.
func (c *AuthConfig) baseURL() *url.URL {
	c.baseMutex.RLock()
	if c.QuarterdeckURL == c.parsedQuarterdeckURL {
		c.baseMutex.RUnlock()
		return c.quarterdeckBase
	}
	c.baseMutex.RUnlock()

	c.baseMutex.Lock()
	defer c.baseMutex.Unlock()
	if c.QuarterdeckURL == c.parsedQuarterdeckURL {
		return c.quarterdeckBase
	}

	c.quarterdeckBase = nil
	c.parsedQuarterdeckURL = ""
	baseURL, err := url.Parse(c.QuarterdeckURL)
	if err != nil {
		return nil
	}
	if baseURL.Host == "" || baseURL.Path != "" {
		return nil
	}

	c.parsedQuarterdeckURL = c.QuarterdeckURL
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
