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
	imageConfigJSON  []byte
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
// previous calls. A shallow copy of params is taken when WithParams is called.
func WithParams(params map[string]any) Option {
	var snap map[string]any
	if params != nil {
		snap = make(map[string]any, len(params))
		maps.Copy(snap, params)
	}
	return func(o *Options) error {
		o.params = snap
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
// previous calls. A deep copy is taken when WithTools is called.
func WithTools(tools []*Tool) Option {
	snap := cloneTools(tools)
	return func(o *Options) error {
		o.tools = snap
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
// capable models. Overwrites previous calls. A copy of modalities is taken
// when WithOutputModalities is called.
func WithOutputModalities(modalities []OutputModality) Option {
	snap := slices.Clone(modalities)
	return func(o *Options) error {
		o.outputModalities = snap
		return nil
	}
}

// WithImageConfigJSON sets provider-specific image generation options as raw
// JSON. Overwrites previous calls. A copy of raw is taken when
// WithImageConfigJSON is called.
func WithImageConfigJSON(raw json.RawMessage) Option {
	snap := slices.Clone([]byte(raw))
	return func(o *Options) error {
		o.imageConfigJSON = snap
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
