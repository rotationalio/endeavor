package api

import (
	"sort"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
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
	Messages []Message   `json:"messages"` // The rendered messages from the prompts.
	Renderer render.Type `json:"renderer"` // The renderer type used to render the prompts.
}

type Message struct {
	Role    horizon.Role `json:"role"`    // The role of the message sender (e.g. system, user, assistant, tool, developer).
	Content string       `json:"content"` // The rendered content of the message.
}

func NewRenderedPrompt(msgs []horizon.Message, renderer render.Type) *RenderedPrompt {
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
