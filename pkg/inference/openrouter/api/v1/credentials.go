package api

import "go.rtnl.ai/endeavor/pkg/web/api/v1/credentials"

type APIKeyCreds struct {
	apiKey string
}

func (c *APIKeyCreds) AccessToken() (string, error) {
	if c.apiKey == "" {
		return "", ErrInvalidCredentials
	}
	return c.apiKey, nil
}

var (
	_ credentials.Credentials = (*APIKeyCreds)(nil)
)
