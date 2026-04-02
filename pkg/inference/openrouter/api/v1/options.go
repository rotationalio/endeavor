package api

import "net/url"

type RequestOption func(o *Options) error

type Options struct {
	data        any
	params      *url.Values
	accessToken string
}

// WithData sets the request body to the given data. If the data is a byte slice,
// it will be used as is. If the data is any other type, it will be encoded to JSON.
func WithData(data any) RequestOption {
	return func(o *Options) error {
		o.data = data
		return nil
	}
}

// WithParams sets the query parameters for the request.
func WithParams(params *url.Values) RequestOption {
	return func(o *Options) error {
		o.params = params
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
