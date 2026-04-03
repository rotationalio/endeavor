package api

import (
	"bytes"
	"net/url"
)

// RequestOption allows us to configure the request when it is created.
type RequestOption func(o *Options) error

// Options collects per-request inference settings.
type Options struct {
	data        []byte
	params      *url.Values
	accessToken string
}

// WithData takes a snapshot of body and sets it as the raw HTTP request body when the option is
// applied. Nil body means no body. Caller's slice may be mutated afterward without affecting the
// stored snapshot.
func WithData(body []byte) RequestOption {
	var snap []byte
	if body != nil {
		snap = bytes.Clone(body)
	}
	return func(o *Options) error {
		o.data = snap
		return nil
	}
}

// WithParams sets query parameters from a snapshot of params taken when WithParams is called.
// Later mutations to the caller's [url.Values] do not affect the stored snapshot.
func WithParams(params *url.Values) RequestOption {
	snap := cloneURLValues(params)
	return func(o *Options) error {
		o.params = snap
		return nil
	}
}

// WithAccessToken sets the access token for the request.
func WithAccessToken(token string) RequestOption {
	return func(o *Options) error {
		o.accessToken = token
		return nil
	}
}

// cloneURLValues clones a [url.Values] map and its value slices.
func cloneURLValues(src *url.Values) *url.Values {
	if src == nil {
		return nil
	}
	dst := make(url.Values, len(*src))
	for k, vs := range *src {
		dst[k] = append([]string(nil), vs...)
	}
	return &dst
}
