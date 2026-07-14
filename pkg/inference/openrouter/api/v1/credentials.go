package api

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
	_ Credentials = (*APIKeyCreds)(nil)
)

type Credentials interface {
	AccessToken() (string, error)
}

type Token string

func (t Token) AccessToken() (string, error) {
	if string(t) == "" {
		return "", ErrInvalidCredentials
	}
	return string(t), nil
}
