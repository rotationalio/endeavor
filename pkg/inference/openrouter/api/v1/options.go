package api

import "net/url"

type RequestOption func(o *Options) error

type Options struct {
	data        any
	params      *url.Values
	accessToken string
}

func WithData(data any) RequestOption {
	return func(o *Options) error {
		o.data = data
		return nil
	}
}

func WithParams(params *url.Values) RequestOption {
	return func(o *Options) error {
		o.params = params
		return nil
	}
}

func WithAccessToken(token string) RequestOption {
	return func(o *Options) error {
		o.accessToken = token
		return nil
	}
}

//FIXME: WithTools ??
