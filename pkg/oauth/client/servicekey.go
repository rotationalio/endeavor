package client

import (
	"errors"
	"net/url"
	"strings"
)

// ServiceKey identifies OAuth client registration for a specific MCP resource (AppURL)
// and authorization server (IssuerURL). Both fields are normalized; use [ServiceKey.Normalize]
// before map lookups or persistence.
//
// AppURL is the canonical MCP HTTP endpoint URL (OAuth resource / canonical server URI).
// Trailing slashes are removed except for root URLs. URL fragments are stripped.
//
// IssuerURL is the canonical issuer identifier from authorization server metadata
// (RFC 8414 "issuer" field), normalized the same way as AppURL.
type ServiceKey struct {
	IssuerURL string
	AppURL    string
}

// Normalize returns a copy of k with IssuerURL and AppURL normalized for stable comparison.
func (k ServiceKey) Normalize() (ServiceKey, error) {
	app, err := normalizeURL(k.AppURL)
	if err != nil {
		return ServiceKey{}, errors.Join(ErrAppURLNormalizeFailed, err)
	}

	iss, err := normalizeURL(k.IssuerURL)
	if err != nil {
		return ServiceKey{}, errors.Join(ErrIssuerURLNormalizeFailed, err)
	}

	return ServiceKey{IssuerURL: iss, AppURL: app}, nil
}

// Validate returns an error if either field is empty or not parseable as an http(s) URL.
func (k ServiceKey) Validate() error {
	// Normalize will catch empty URLs and invalid URLs.
	_, err := k.Normalize()
	return err
}

// normalizeURL normalizes a URL by processing it through [url.Parse] and then
// removing trailing slashes and fragments. It returns an error if the URL is
// empty or not parseable as an http(s) URL.
func normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrEmptyURL
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", ErrURLSchemeNotHTTP
	}

	u.Fragment = ""

	return strings.TrimSuffix(u.String(), "/"), nil
}
