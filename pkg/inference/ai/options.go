package ai

import (
	"encoding/json"
	"maps"
	"slices"
)

// Option supports options at inference time.
type Option func(o *Options) error

// Options collects per-request inference settings.
type Options struct {
	returnUsage      bool
	params           map[string]any
	apiKey           string
	tools            []*Tool
	outputModalities []OutputModality
	imageConfigJSON  json.RawMessage
}

// ParseOptions applies options and returns the aggregate.
func ParseOptions(opts ...Option) (*Options, error) {
	options := &Options{}

	for _, opt := range opts {
		if err := opt(options); err != nil {
			return nil, err
		}
	}

	return options, nil
}

// ReturnUsage enables returning usage information for the request. By default,
// usage is not returned.
func ReturnUsage() Option {
	return func(o *Options) error {
		o.returnUsage = true
		return nil
	}
}

// WithParams merges arbitrary top-level JSON keys into the chat-completions
// body (e.g. temperature, max_tokens, modalities, etc.). Unknown keys are sent
// as-is; callers should not rely on the server accepting them. Overwrites
// previous calls.
func WithParams(params map[string]any) Option {
	return func(o *Options) error {
		if params == nil {
			o.params = nil
			return nil
		}
		cp := make(map[string]any, len(params))
		maps.Copy(cp, params)
		o.params = cp
		return nil
	}
}

// WithAPIKey sets the API key for this request. Overwrites previous calls.
func WithAPIKey(apiKey string) Option {
	return func(o *Options) error {
		o.apiKey = apiKey
		return nil
	}
}

// WithTools attaches tool definitions for tool-calling models. Overwrites
// previous calls.
func WithTools(tools []*Tool) Option {
	return func(o *Options) error {
		o.tools = cloneTools(tools)
		return nil
	}
}

// OutputModality names a requested model output channel for multimodal APIs.
type OutputModality string

const (
	OutputModalityText  OutputModality = "text"
	OutputModalityImage OutputModality = "image"
	OutputModalityAudio OutputModality = "audio"
)

// WithOutputModalities requests output kinds (e.g. text, image, audio) for
// capable models. Overwrites previous calls.
func WithOutputModalities(modalities []OutputModality) Option {
	return func(o *Options) error {
		o.outputModalities = slices.Clone(modalities)
		return nil
	}
}

// WithImageConfigJSON sets provider-specific image generation options as raw
// JSON. Overwrites previous calls.
func WithImageConfigJSON(raw json.RawMessage) Option {
	return func(o *Options) error {
		o.imageConfigJSON = json.RawMessage(slices.Clone([]byte(raw)))
		return nil
	}
}

// ReturnUsage is true if the caller asked to include usage in the response.
func (o *Options) ReturnUsage() bool {
	return o.returnUsage
}

// Params returns merged top-level request parameters, or nil.
func (o *Options) Params() map[string]any {
	return o.params
}

// APIKey returns the per-request API key override, or empty when unset.
func (o *Options) APIKey() string {
	return o.apiKey
}

// Tools returns tool definitions for the request, or nil.
func (o *Options) Tools() []*Tool {
	return o.tools
}

// OutputModalities returns requested output modalities, or nil.
func (o *Options) OutputModalities() []OutputModality {
	return o.outputModalities
}

// ImageConfigJSON returns raw image_config JSON, or nil.
func (o *Options) ImageConfigJSON() json.RawMessage {
	return o.imageConfigJSON
}
