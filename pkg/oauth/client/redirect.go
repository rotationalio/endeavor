package client

import (
	"errors"
	"net/url"
	"strings"
)

// RedirectURL joins an application origin (scheme://host[:port]) with a callback path.
// Origin should be the public base URL of the Endeavor web UI (e.g. config Origin).
// Path must start with "/" and is appended without duplicating slashes.
func RedirectURL(origin, callbackPath string) (string, error) {
	origin = strings.TrimSpace(origin)
	if origin == "" {
		return "", ErrEmptyOAuthOrigin
	}

	if !strings.HasPrefix(callbackPath, "/") {
		return "", ErrOAuthCallbackPathMustStartWithSlash
	}

	base, err := url.Parse(origin)
	if err != nil {
		return "", errors.Join(ErrParseOAuthOrigin, err)
	}

	if base.Scheme != "http" && base.Scheme != "https" {
		return "", ErrOAuthOriginSchemeNotHTTP
	}

	rel, err := url.Parse(callbackPath)
	if err != nil {
		return "", errors.Join(ErrParseOAuthCallbackPath, err)
	}

	out := base.ResolveReference(rel)
	return out.String(), nil
}
