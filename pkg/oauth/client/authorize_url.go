package client

import (
	"errors"
	"net/url"
)

// ParseStateFromAuthorizeURL extracts the OAuth2 "state" query parameter from the IdP authorization URL.
func ParseStateFromAuthorizeURL(authorizeURL string) (string, error) {
	u, err := url.Parse(authorizeURL)
	if err != nil {
		return "", errors.Join(ErrParseAuthorizeURL, err)
	}
	s := u.Query().Get("state")
	if s == "" {
		return "", ErrOAuthAuthorizeURLMissingState
	}
	return s, nil
}
