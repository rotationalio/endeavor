package ai

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
)

const (
	expireModels = 24 * time.Hour
)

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

type TextResponse struct {
	Choices []TextChoice
	Usage   Usage
}

type TextChoice struct {
	Text         string // The generated text.
	FinishReason string // The reason for finishing the generation (e.g., "stop", "length").
}

type ChatResponse struct {
	ID      string // Unique identifier for the chat response.
	Choices []ChatChoice
	Usage   Usage
}

type ChatChoice struct {
	Message      ChatMessage // The generated message in chat format.
	FinishReason string      // The reason for finishing the generation (e.g., "stop", "length").
	ToolCalls    []*ToolCall // Tool calls for when the FinishReason is "tool_call"
}

type ChatMessage struct {
	Role       enum.RoleType // The role of the message sender (e.g., "system", "user", "assistant").
	Content    string        // The content of the message.
	ToolCallID string        // The ID for a tool call if this is the result for that tool call
}

type Usage struct {
	InputTokens    int64     // The number of input tokens used.
	OutputTokens   int64     // The number of output tokens generated.
	TotalTokens    int64     // The total number of tokens (input + output).
	InferenceStart time.Time // The timestamp when the inference was performed.
	InferenceEnd   time.Time // The timestamp when the inference was completed.
	APICost        float64   // The cost of the generation in USD.
	EnergyCost     float64   // The cost of the generation in kWh.
}
