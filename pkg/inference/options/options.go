package options

// InferenceOption supports options at inference time.
type InferenceOption func(o *Options) error

type Options struct {
	apiKey string
}

func ParseOptions(opts ...InferenceOption) (*Options, error) {
	options := &Options{}

	for _, opt := range opts {
		if err := opt(options); err != nil {
			return nil, err
		}
	}

	return options, nil
}

func WithAPIKey(apiKey string) InferenceOption {
	return func(o *Options) error {
		o.apiKey = apiKey
		return nil
	}
}

func (o *Options) APIKey() string {
	return o.apiKey
}
