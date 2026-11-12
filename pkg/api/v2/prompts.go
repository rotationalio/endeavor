package api

import (
	"encoding/json"
	"sort"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/x/validation"
)

type PromptRenderRequest struct {
	Renderer render.Type `json:"renderer"` // The renderer type used to render the prompts (sprintf, jinja, go).
	Prompts  []Prompt    `json:"prompts"`  // The ordered list of prompts to render.
}

type Prompt struct {
	Index    uint         `json:"index"`    // The index of the prompt in the ordered list.
	Role     prompts.Role `json:"role"`     // The role of the message sender (e.g. system, user, assistant, tool, developer).
	Template string       `json:"template"` // The template to render for the message.
}

type RenderedPrompt struct {
	Messages []Message   `json:"messages"` // The rendered messages from the prompts.
	Renderer render.Type `json:"renderer"` // The renderer type used to render the prompts.
	Error    string      `json:"error"`    // The error message if the prompts could not be rendered.
}

type Message struct {
	Role    prompts.Role `json:"role"`    // The role of the message sender (e.g. system, user, assistant, tool, developer).
	Content string       `json:"content"` // The rendered content of the message.
}

func NewRenderedPrompt(msgs prompts.Prompts, renderer render.Type) *RenderedPrompt {
	out := &RenderedPrompt{
		Messages: make([]Message, len(msgs)),
		Renderer: renderer,
	}

	for i := range msgs {
		out.Messages[i] = Message{
			Role:    msgs[i].Role,
			Content: msgs[i].Content,
		}
	}
	return out
}

func (p *Prompt) IsZero() bool {
	return p == nil || (p.Index == 0 && p.Role == prompts.RoleUnknown && p.Template == "")
}

func (r *PromptRenderRequest) Validate() (err error) {
	r.Normalize()

	if r.Renderer == render.Unknown {
		err = validation.Error(err, validation.Missing("renderer"))
	}

	prev := uint(0)
	for i, prompt := range r.Prompts {
		if i == 0 {
			prev = prompt.Index
		} else {
			if prompt.Index != prev+1 {
				err = validation.Error(err, validation.Incorrect("index", "prompt index must be sequential and increase by 1").SubfieldArray("prompts", i))
			}
			prev = prompt.Index
		}

		if prompt.Role == prompts.RoleUnknown {
			err = validation.Error(err, validation.Missing("role").SubfieldArray("prompts", i))
		}

		if prompt.Template == "" {
			err = validation.Error(err, validation.Missing("template").SubfieldArray("prompts", i))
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

func (r *PromptRenderRequest) Horizon() (out templates.Templates) {
	out = make(templates.Templates, len(r.Prompts))
	for i := range r.Prompts {
		out[i] = &templates.Template{
			Index:    r.Prompts[i].Index,
			Role:     r.Prompts[i].Role,
			Content:  r.Prompts[i].Template,
			Renderer: r.Renderer,
		}
	}
	return out
}

//============================================================================
// Horizon to API Prompts Conversion
//============================================================================

// Convert a slice of Horizon prompts to a slice of API prompts.
func ConvertHorizon(prompts prompts.Prompts) []*Prompt {
	out := make([]*Prompt, len(prompts))
	for i := range prompts {
		out[i] = &Prompt{
			Index:    prompts[i].Index,
			Role:     prompts[i].Role,
			Template: prompts[i].Content,
		}
	}
	return out
}

// Ensure the API prompts are serialized as Horizon types for the Horizon runner.
func HorizonPrompts(prompts []*Prompt, renderer render.Type) templates.Templates {
	out := make(templates.Templates, len(prompts))
	for i := range prompts {
		// Do not include any zero valued prompts.
		if prompts[i].IsZero() {
			continue
		}

		out[i] = &templates.Template{
			Index:    prompts[i].Index,
			Role:     prompts[i].Role,
			Content:  prompts[i].Template,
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

	// Stored prompts use "template" in the legacy format and "content" in the
	// current format. DecodeExperimentPrompts normalizes both to Horizon content;
	// the API still exposes that value as Template below.
	prompts, err := models.DecodeExperimentPrompts(jsonb.JSONB)
	if err != nil {
		return nil, err
	}

	out := make([]*Prompt, len(prompts))
	for i, prompt := range prompts {
		if prompt == nil {
			continue
		}
		out[i] = &Prompt{
			Index:    prompt.Index,
			Role:     prompt.Role,
			Template: prompt.Content,
		}
	}
	return out, nil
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

	var messages []prompts.Prompt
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
