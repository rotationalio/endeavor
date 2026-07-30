package endpoints

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
)

var (
	baseMu  sync.RWMutex
	baseURL *url.URL
)

// SetBaseURL configures the absolute URL prefix used by every [Endpoint] created
// after this call. The URL must include scheme and host; any path prefix is accepted
// and endpoint segments are joined onto it.
//
// Example:
//
//	if err := endpoints.SetBaseURL("https://example.com/api"); err != nil {
//	    return err
//	}
func SetBaseURL(raw string) error {
	u, err := parseBaseURL(raw)
	if err != nil {
		return err
	}
	setBaseURL(u)
	return nil
}

// WithBaseURL runs fn while raw is the active base URL, then restores whatever was
// configured before the call (including unset). Pass an empty string to run fn with
// no base URL configured. This is useful in tests and other short-lived scopes.
//
// Example:
//
//	err := endpoints.WithBaseURL("https://example.com/api", func() error {
//	    ep, err := endpoints.New(env, nil, component)
//	    // ...
//	    return err
//	})
func WithBaseURL(raw string, fn func() error) error {
	prev := snapshotBaseURL()
	defer setBaseURL(prev)

	if trimmed := strings.TrimSpace(raw); trimmed != "" {
		if err := SetBaseURL(trimmed); err != nil {
		    return err
		}
	} else 
	    setBaseURL(nil)
	}

	return fn()
}

// BaseURL returns the configured API prefix set by [SetBaseURL].
func BaseURL() (*url.URL, error) {
	baseMu.RLock()
	defer baseMu.RUnlock()
	if baseURL == nil {
		return nil, ErrNoBaseURL
	}
	u := *baseURL
	return &u, nil
}

func parseBaseURL(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("endpoints: %w: empty URL", ErrNoBaseURL)
	}

	u, err := url.Parse(strings.TrimRight(raw, "/"))
	if err != nil {
		return nil, fmt.Errorf("endpoints: parse base URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("endpoints: base URL must include scheme and host")
	}
	return u, nil
}

func setBaseURL(u *url.URL) {
	baseMu.Lock()
	defer baseMu.Unlock()
	baseURL = u
}

func snapshotBaseURL() *url.URL {
	baseMu.RLock()
	defer baseMu.RUnlock()
	if baseURL == nil {
		return nil
	}
	u := *baseURL
	return &u
}
