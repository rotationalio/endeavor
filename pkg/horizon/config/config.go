package config

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/clients"
	"go.rtnl.ai/ulid"
)

type HorizonTask struct {
	ID           ulid.ULID              `json:"id"`
	Name         string                 `json:"name"`
	Description  string                 `json:"description,omitempty"`
	InputType    enum.MimeType          `json:"input_type"`
	InputSchema  string                 `json:"input_schema,omitempty"`
	OutputType   enum.MimeType          `json:"output_type"`
	OutputSchema string                 `json:"output_schema,omitempty"`
	LLM          LLM                    `json:"llm"`
	Prompts      []Prompt               `json:"prompts"`
	Clients      []clients.ClientConfig `json:"clients"`
	Environment  Environment            `json:"environment"`
}

type LLM struct {
	Slug        string         `json:"slug"`
	ModelParams map[string]any `json:"model_params,omitempty"`
}

type Prompt struct {
	Index    uint                `json:"index"`
	Role     string              `json:"role"`
	Template string              `json:"template"`
	Renderer enum.TemplateFormat `json:"renderer"`
}

type Environment struct {
	Name    string `json:"name"`    // production, staging, development, etc.
	Version uint   `json:"version"` // 1, 2, 3, etc.
}
