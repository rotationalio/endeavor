package compass

import (
	"net/http"

	"go.rtnl.ai/endeavor/pkg/api/v2/credentials"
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
