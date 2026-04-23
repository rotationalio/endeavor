package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/prompts"
)

// Prompt represents a prompt template that can be rendered for an LLM.
type Prompt struct {
	Index    uint          `json:"index"`    // The order of the prompt in a prompt sequence
	Role     enum.RoleType `json:"role"`     // The role associated with the prompt (e.g. user, assistant)
	Template string        `json:"template"` // The template to render
	Renderer render.Type   `json:"renderer"` // How the template should be rendered (e.g. f-string, jinja, go)
}

type Prompts []*Prompt

// Render the prompts using the provided data into OpenAI chat messages format.
func (p Prompts) Render(context map[string]any) (messages MessagePrompt, err error) {
	messages = make(MessagePrompt, 0, len(p))
	for _, m := range p {
		// TODO: Return validation warnings
		rendered := &ChatMessage{
			Role: m.Role,
		}

		if rendered.Content, err = prompts.Render(m.Template, m.Renderer, context); err != nil {
			return nil, err
		}
		messages = append(messages, rendered)
	}
	return messages, nil
}

func (p *Prompts) Scan(src interface{}) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), &p)
	case []byte:
		return json.Unmarshal(v, &p)
	}

	return fmt.Errorf("cannot scan %T into prompts", src)
}

func (p Prompts) Value() (driver.Value, error) {
	return json.Marshal(p)
}
