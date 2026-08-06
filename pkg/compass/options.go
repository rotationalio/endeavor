package compass

import (
	"net/http"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/radish/backoff"
)

// ClientOption allows us to configure the APIv1 client when it is created.
type ClientOption func(c *Compassv1) error

func WithClient(client *http.Client) ClientOption {
	return func(c *Compassv1) error {
		c.client = client
		return nil
	}
}

func WithAccessToken(token string) ClientOption {
	return func(c *Compassv1) error {
		c.creds = credentials.Token(token)
		return nil
	}
}

func WithBackoff(cfg backoff.Config) ClientOption {
	return func(c *Compassv1) (err error) {
		c.backoff, err = backoff.New(cfg)
		return err
	}
}

func WithMaxRetries(maxRetries int) ClientOption {
	return func(c *Compassv1) error {
		c.maxRetries = maxRetries
		return nil
	}
}
