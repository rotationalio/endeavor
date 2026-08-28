package api

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/pkoukk/tiktoken-go"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/tidal/fields"
)

type PromptRenderRequest struct {
	Renderer render.Type `json:"renderer"` // The renderer type used to render the prompts (sprintf, jinja, go).
	Prompts  []Prompt    `json:"prompts"`  // The ordered list of prompts to render.
}

type Prompt struct {
	Index    uint         `json:"index"`    // The index of the prompt in the ordered list.
	Role     horizon.Role `json:"role"`     // The role of the message sender (e.g. system, user, assistant, tool, developer).
	Template string       `json:"template"` // The template to render for the message.
}

type RenderedPrompt struct {
	Tokens   int         `json:"tokens"`   // The number of tokens in the rendered prompt.
	Messages []Message   `json:"messages"` // The rendered messages from the prompts.
	Renderer render.Type `json:"renderer"` // The renderer type used to render the prompts.
}

type Message struct {
	Role    horizon.Role `json:"role"`    // The role of the message sender (e.g. system, user, assistant, tool, developer).
	Content string       `json:"content"` // The rendered content of the message.
}

func TokenCount(text string) (int, error) {
	const (
		encoding = "o200k_base" // Tokenizer for gpt-4o, gpt-4.1, and gpt-4.5
	)
	tke, err := tiktoken.GetEncoding(encoding)
	if err != nil {
		return -1, fmt.Errorf("get %s encoding: %w", encoding, err)
	}

	tokens := tke.Encode(text, nil, nil)
	return len(tokens), nil
}

func NewRenderedPrompt(msgs []horizon.Message, renderer render.Type) (*RenderedPrompt, error) {
	text := ""
	for _, msg := range msgs {
		text += " " + msg.Content
	}

	tokenCount, err := TokenCount(text)
	if err != nil {
		return nil, fmt.Errorf("token count: %w", err)
	}
	out := &RenderedPrompt{
		Tokens:   tokenCount,
		Messages: make([]Message, len(msgs)),
		Renderer: renderer,
	}

	for i := range msgs {
		out.Messages[i] = Message{
			Role:    msgs[i].Role,
			Content: msgs[i].Content,
		}
	}
	return out, nil
}

func (p *Prompt) IsZero() bool {
	return p == nil || (p.Index == 0 && p.Role == horizon.RoleUnknown && p.Template == "")
}

func (r *PromptRenderRequest) Validate() (err error) {
	r.Normalize()

	if r.Renderer == render.Unknown {
		err = errors.ValidationError(err, errors.MissingField("renderer"))
	}

	prev := uint(0)
	for i, prompt := range r.Prompts {
		if i == 0 {
			prev = prompt.Index
		} else {
			if prompt.Index != prev+1 {
				err = errors.ValidationError(err, errors.IncorrectField("index", "prompt index must be sequential and increase by 1").SubfieldArray("prompts", i))
			}
			prev = prompt.Index
		}

		if prompt.Role == horizon.RoleUnknown {
			err = errors.ValidationError(err, errors.MissingField("role").SubfieldArray("prompts", i))
		}

		if prompt.Template == "" {
			err = errors.ValidationError(err, errors.MissingField("template").SubfieldArray("prompts", i))
		}
	}
	return err
}

func (r *PromptRenderRequest) Normalize() {
	// Sort the prompts by index.
	sort.Slice(r.Prompts, func(i, j int) bool {
		return r.Prompts[i].Index < r.Prompts[j].Index
	})

	for i := range r.Prompts {
		r.Prompts[i].Template = strings.TrimSpace(r.Prompts[i].Template)
	}
}

func (r *PromptRenderRequest) Horizon() (out horizon.Prompts) {
	out = make(horizon.Prompts, len(r.Prompts))
	for i := range r.Prompts {
		out[i] = horizon.Prompt{
			Index:    r.Prompts[i].Index,
			Role:     r.Prompts[i].Role,
			Template: r.Prompts[i].Template,
			Renderer: r.Renderer,
		}
	}
	return out
}

//============================================================================
// Horizon to API Prompts Conversion
//============================================================================

// Convert a slice of Horizon prompts to a slice of API prompts.
func ConvertHorizon(prompts horizon.Prompts) []*Prompt {
	out := make([]*Prompt, len(prompts))
	for i := range prompts {
		out[i] = &Prompt{
			Index:    prompts[i].Index,
			Role:     prompts[i].Role,
			Template: prompts[i].Template,
		}
	}
	return out
}

// Ensure the API prompts are serialized as Horizon types for the Horizon runner.
func HorizonPrompts(prompts []*Prompt, renderer render.Type) horizon.Prompts {
	out := make(horizon.Prompts, len(prompts))
	for i := range prompts {
		// Do not include any zero valued prompts.
		if prompts[i].IsZero() {
			continue
		}

		out[i] = horizon.Prompt{
			Index:    prompts[i].Index,
			Role:     prompts[i].Role,
			Template: prompts[i].Template,
			Renderer: renderer,
		}
	}
	return out
}

// UnmarshalHorizon from a nullable JSONB field into a slice of API prompts.
func UnmarshalHorizon(jsonb fields.NullJSONB) ([]*Prompt, error) {
	// If not valid, return nil for the prompts slice.
	if !jsonb.Valid {
		return nil, nil
	}

	var prompts horizon.Prompts
	if err := json.Unmarshal(jsonb.JSONB, &prompts); err != nil {
		return nil, err
	}

	return ConvertHorizon(prompts), nil
}

// MarshalHorizon from a slice of API prompts into a nullable JSONB field.
func MarshalHorizon(prompts []*Prompt, renderer render.Type) (_ fields.NullJSONB, err error) {
	if len(prompts) == 0 {
		return fields.NullJSONB{Valid: false}, nil
	}

	out := HorizonPrompts(prompts, renderer)
	if len(out) == 0 {
		return fields.NullJSONB{Valid: false}, nil
	}

	var data []byte
	if data, err = json.Marshal(out); err == nil {
		return fields.NullJSONB{JSONB: data, Valid: len(data) > 0}, nil
	}
	return fields.NullJSONB{Valid: false}, err
}

// UnmarshalMessages from a nullable JSONB field into a slice of API messages.
func UnmarshalMessages(jsonb fields.NullJSONB) (out []*Message, err error) {
	// If not valid, return nil for the messages slice.
	if !jsonb.Valid {
		return nil, nil
	}

	var messages []horizon.Message
	if err = json.Unmarshal(jsonb.JSONB, &messages); err != nil {
		return nil, err
	}

	out = make([]*Message, len(messages))
	for i := range messages {
		out[i] = &Message{
			Role:    messages[i].Role,
			Content: messages[i].Content,
		}
	}
	return out, nil
}
