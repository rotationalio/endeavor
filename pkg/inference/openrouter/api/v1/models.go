package api

import (
	"strconv"
	"time"

	"go.rtnl.ai/endeavor/pkg/inference/ai"
)

type ModelArchitecture struct {
	InputModalities  []string `json:"input_modalities"`  // Input modalities supported by the model.
	OutputModalities []string `json:"output_modalities"` // Output modalities supported by the model.
	Tokenizer        string   `json:"tokenizer"`
}

type ModelTopProvider struct {
	IsModerated         bool    `json:"is_moderated"`                    // Indicates if the model is moderated
	ContextLength       float64 `json:"context_length,omitempty"`        // Context length for the model.
	MaxCompletionTokens float64 `json:"max_completion_tokens,omitempty"` // Maximum completion tokens for the model.
}

type ModelPricing struct {
	Prompt            string `json:"prompt"`             // Cost of prompt tokens in USD.
	Completion        string `json:"completion"`         // Cost of completion tokens in USD.
	Image             string `json:"image"`              // Cost of image tokens in USD.
	Request           string `json:"request"`            // Cost of request in USD.
	WebSearch         string `json:"web_search"`         // Cost of web search in USD.
	InternalReasoning string `json:"internal_reasoning"` // Cost of internal reasoning in USD.
}

type Model struct {
	ID               string            `json:"id"`                   // Unique identifier for the model.
	Name             string            `json:"name"`                 // Name of the model.
	Created          int64             `json:"created"`              // Creation timestamp.
	Description      string            `json:"description"`          // Description of the model.
	Architecture     ModelArchitecture `json:"architecture"`         // Model architecture details.
	TopProvider      ModelTopProvider  `json:"top_provider"`         // Top provider information.
	Pricing          ModelPricing      `json:"pricing"`              // Pricing information.
	CanonicalSlug    string            `json:"canonical_slug"`       // Canonical slug for the model.
	ContextLength    int               `json:"context_length"`       // Context length for the model.
	HuggingFaceID    string            `json:"hugging_face_id"`      // Hugging Face model ID.
	PerRequestLimits map[string]string `json:"per_request_limits"`   // Per-request limits.
	SupportedParams  []string          `json:"supported_parameters"` // Supported parameters.
}

type ModelList struct {
	Data []Model `json:"data"`
}

func (m ModelList) Generic() (out []*ai.Model, err error) {
	out = make([]*ai.Model, 0, len(m.Data))
	for _, model := range m.Data {
		m := &ai.Model{
			ID:              model.ID,
			Name:            model.Name,
			Created:         time.Unix(model.Created, 0),
			Description:     model.Description,
			Slug:            model.CanonicalSlug,
			Context:         int64(model.ContextLength),
			HuggingFaceID:   model.HuggingFaceID,
			SupportedParams: model.SupportedParams,
		}

		if m.InputCost, err = strconv.ParseFloat(model.Pricing.Prompt, 64); err != nil {
			return nil, err
		}

		if m.OutputCost, err = strconv.ParseFloat(model.Pricing.Completion, 64); err != nil {
			return nil, err
		}

		// Touch the model to set the expiration time.
		// NOTE: the TTL cache will not store the model if it is expired.
		m.Touch()

		// TODO: Include provider information

		out = append(out, m)
	}
	return out, nil
}
