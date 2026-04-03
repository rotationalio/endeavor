package ai

import (
	"encoding/json"
	"time"
)

// ChatResponse is a non-streaming chat completion from a provider.
type ChatResponse struct {
	ID      string // Unique identifier for the chat response.
	Model   string // Effective model id returned by the provider, if any.
	Choices []ChatChoice
	Usage   Usage
}

// ChatChoice is one alternative message from a chat completion.
type ChatChoice struct {
	Message            ChatMessage // The generated message in chat format.
	FinishReason       string      // Normalized finish reason (e.g. "stop", "length").
	NativeFinishReason string      // Provider-native finish reason when different from FinishReason.
}

// Usage summarizes token counts, timing, and cost for a generation.
type Usage struct {
	InputTokens    int64           // The number of input tokens used.
	OutputTokens   int64           // The number of output tokens generated.
	TotalTokens    int64           // The total number of tokens (input + output).
	InferenceStart time.Time       // The timestamp when the inference was performed.
	InferenceEnd   time.Time       // The timestamp when the inference was completed.
	APICost        float64         // The cost of the generation in USD.
	EnergyCost     float64         // The cost of the generation in kWh.
	Extra          json.RawMessage // Opaque provider usage fields (cost breakdown, cache, etc.).
}
