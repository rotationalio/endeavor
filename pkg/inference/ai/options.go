package ai

// Option supports options at inference time.
type Option func(o *Options) error

type Options struct {
	returnUsage bool
	params      map[string]any
	apiKey      string
	tools       []*Tool
}

func ParseOptions(opts ...Option) (*Options, error) {
	options := &Options{}

	for _, opt := range opts {
		if err := opt(options); err != nil {
			return nil, err
		}
	}

	return options, nil
}

// Enable returning usage information for the request. By default, usage info is not
// returned.
func ReturnUsage() Option {
	return func(o *Options) error {
		o.returnUsage = true
		return nil
	}
}

// Specify model parameters for the request, such as temperature or max tokens.
func WithModelParams(params map[string]any) Option {
	return func(o *Options) error {
		o.params = params
		return nil
	}
}

// Option to specify an API key for the request.
func WithAPIKey(apiKey string) Option {
	return func(o *Options) error {
		o.apiKey = apiKey
		return nil
	}
}

func WithTools(tools []*Tool) Option {
	return func(o *Options) error {
		o.tools = tools
		return nil
	}
}

func (o *Options) ReturnUsage() bool {
	return o.returnUsage
}

func (o *Options) Params() map[string]any {
	return o.params
}

func (o *Options) APIKey() string {
	return o.apiKey
}

func (o *Options) Tools() []*Tool {
	return o.tools
}
