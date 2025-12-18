package api

import (
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
)

type ChatCompletionRequest struct {
	ModelParams
	Model    string       `json:"model"`
	Messages []Message    `json:"messages"`
	Usage    UsageRequest `json:"usage,omitempty"`
	Tools    []*ai.Tool   `json:"tools,omitempty"`
}

type Message struct {
	Role       enum.RoleType `json:"role"`
	Content    string        `json:"content"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
}

type UsageRequest struct {
	Include bool `json:"include,omitempty"`
}

// ModelParams use omitzero semantics to distinguish between unset and zero values.
type ModelParams struct {
	MaxTokens         IntValue   `json:"max_tokens,omitempty,omitzero"`
	Temperature       FloatValue `json:"temperature,omitempty,omitzero"`
	Seed              IntValue   `json:"seed,omitempty,omitzero"`
	TopP              FloatValue `json:"top_p,omitempty,omitzero"`
	TopK              IntValue   `json:"top_k,omitempty,omitzero"`
	FrequencyPenalty  FloatValue `json:"frequency_penalty,omitempty,omitzero"`
	PresencePenalty   FloatValue `json:"presence_penalty,omitempty,omitzero"`
	RepetitionPenalty FloatValue `json:"repetition_penalty,omitempty,omitzero"`
	MinP              FloatValue `json:"min_p,omitempty,omitzero"`
	TopA              FloatValue `json:"top_a,omitempty,omitzero"`
}

func (p *ModelParams) UnmarshalJSON(data []byte) (err error) {
	// Unmarshal into a map to handle omitzero semantics.
	var raw map[string]json.RawMessage
	if err = json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// Unmarshal each field individually, ignoring zero values.
	for key, value := range raw {
		switch key {
		case "max_tokens":
			if value != nil {
				var v int
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.MaxTokens = NewIntValue(v)
			}
		case "temperature":
			if value != nil {
				var v float64
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.Temperature = NewFloatValue(v)
			}
		case "seed":
			if value != nil {
				var v int
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.Seed = NewIntValue(v)
			}
		case "top_p":
			if value != nil {
				var v float64
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.TopP = NewFloatValue(v)
			}
		case "top_k":
			if value != nil {
				var v int
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.TopK = NewIntValue(v)
			}
		case "frequency_penalty":
			if value != nil {
				var v float64
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.FrequencyPenalty = NewFloatValue(v)
			}
		case "presence_penalty":
			if value != nil {
				var v float64
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.PresencePenalty = NewFloatValue(v)
			}
		case "repetition_penalty":
			if value != nil {
				var v float64
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.RepetitionPenalty = NewFloatValue(v)
			}
		case "min_p":
			if value != nil {
				var v float64
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.MinP = NewFloatValue(v)
			}
		case "top_a":
			if value != nil {
				var v float64
				if err = json.Unmarshal(value, &v); err != nil {
					return err
				}
				p.TopA = NewFloatValue(v)
			}
		}
	}

	return nil
}

type ChatCompletionResponse struct {
	ID      string   `json:"id,omitempty"`
	Choices []Choice `json:"choices,omitempty"`
	Usage   Usage    `json:"usage,omitempty"`
}

type Choice struct {
	Message      Message        `json:"message"`
	FinishReason string         `json:"finish_reason,omitempty"`
	ToolCalls    []*ai.ToolCall `json:"tool_calls,omitempty"`
}

type Usage struct {
	CompletionTokens        int                     `json:"completion_tokens"`
	CompletionTokensDetails CompletionTokensDetails `json:"completion_tokens_details"`
	Cost                    float64                 `json:"cost"`
	CostDetails             CostDetails             `json:"cost_details"`
	PromptTokens            int                     `json:"prompt_tokens"`
	PromptTokensDetails     PromptTokensDetails     `json:"prompt_tokens_details"`
	TotalTokens             int                     `json:"total_tokens"`
}

type CompletionTokensDetails struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}

type CostDetails struct {
	UpstreamInferenceCost float64 `json:"upstream_inference_cost"`
}

type PromptTokensDetails struct {
	CachedTokens int `json:"cached_tokens"`
}

// Parse options onto the request struct. This ignores any options that are not
// directly specified (or mispelled) in the provided options map.
func (req *ChatCompletionRequest) ParseParams(options map[string]any) (err error) {
	if options == nil {
		return nil
	}

	// Unmarshal the options into the request struct.
	var data []byte
	if data, err = json.Marshal(options); err != nil {
		return err
	}

	if err = json.Unmarshal(data, &req.ModelParams); err != nil {
		return err
	}

	return nil
}

// Convert a ChatCompletionResponse to a generic AI response.
func (r ChatCompletionResponse) Generic() (out *ai.ChatResponse) {
	// TODO: Compute energy cost estimate
	out = &ai.ChatResponse{
		ID:      r.ID,
		Choices: make([]ai.ChatChoice, 0, len(r.Choices)),
		Usage: ai.Usage{
			InputTokens:  int64(r.Usage.PromptTokens),
			OutputTokens: int64(r.Usage.CompletionTokens),
			TotalTokens:  int64(r.Usage.TotalTokens),
			APICost:      r.Usage.Cost,
		},
	}

	for _, choice := range r.Choices {
		out.Choices = append(out.Choices, ai.ChatChoice{
			Message: ai.ChatMessage{
				Role:    choice.Message.Role,
				Content: choice.Message.Content,
			},
			FinishReason: choice.FinishReason,
			ToolCalls:    choice.ToolCalls,
		})
	}

	return out
}
