package ai

import "time"

const expireModels = 24 * time.Hour

// A model contains metadata about a model hosted by a provider.
type Model struct {
	ID              string     // An identifier used to reference a model in the context of a provider.
	Name            string     // Human-readable name of the model.
	Created         time.Time  // The time the model was created.
	Description     string     // Description of the model.
	Slug            string     // A slug used to reference the model in URLs.
	HuggingFaceID   string     // The Hugging Face model ID, if applicable.
	SupportedParams []string   // A list of supported parameters for the model.
	Providers       []Provider // A list of providers hosting the model.
	Context         int64      // The context length of the model in tokens.
	InputCost       float64    // The cost of input tokens (usually per million) for the model in USD.
	OutputCost      float64    // The cost of output tokens (usually per million) for the model in USD.
	retrieved       time.Time
}

func (m *Model) Key() string {
	return m.ID
}

func (m *Model) Value() any {
	return m
}

func (m *Model) Touch() {
	m.retrieved = time.Now()
}

func (m *Model) Expired() bool {
	return time.Since(m.retrieved) > expireModels
}

// Provider contains metadata about a provider hosting a model.
type Provider struct {
	Name      string // The name of the provider hosting the model.
	Streaming bool   // Whether this provider supports streaming responses.
	MayTrain  bool   // Whether this provider can train on prompts and completions.
}
