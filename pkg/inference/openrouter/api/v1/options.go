package api

import (
	"bytes"
	"net/url"
)

type RequestOption func(o *Options) error

type Options struct {
	data        any
	params      *url.Values
	accessToken string
}

// WithData sets the request body to the given data. If the data is a byte slice,
// a copy is stored. If the data is any other type, it will be encoded to JSON when
// the request is built (the value is stored by reference).
func WithData(data any) RequestOption {
	return func(o *Options) error {
		switch v := data.(type) {
		case []byte:
			o.data = bytes.Clone(v)
		default:
			o.data = data
		}
		return nil
	}
}

// WithParams sets the query parameters for the request. The map and each value
// slice are copied so later mutations to the caller's [url.Values] do not apply.
func WithParams(params *url.Values) RequestOption {
	return func(o *Options) error {
		o.params = cloneURLValues(params)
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
