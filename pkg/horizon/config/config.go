package config

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/clients"
	"go.rtnl.ai/ulid"
)

type HorizonTask struct {
	ID                    ulid.ULID              `json:"id"`                               // The ID of the task
	Name                  string                 `json:"name"`                             // The name of the task
	Description           string                 `json:"description,omitempty"`            // The description of the task
	Environment           Environment            `json:"environment"`                      // The environment of the task
	InputType             enum.MimeType          `json:"input_type"`                       // The input type of the task
	InputSchema           string                 `json:"input_schema,omitempty"`           // The input schema of the task
	OutputType            enum.MimeType          `json:"output_type"`                      // The output type of the task
	OutputSchema          string                 `json:"output_schema,omitempty"`          // The output schema of the task
	LLM                   LLM                    `json:"llm"`                              // The LLM used for the task
	Prompts               []Prompt               `json:"prompts"`                          // The prompts used for the task
	Clients               []clients.ClientConfig `json:"clients"`                          // The clients used for the task
	AvailableCapabilities *AvailableCapabilities `json:"available_capabilities,omitempty"` // The capabilities enabled for the task
}

type Environment struct {
	Name    string `json:"name"`    // production, staging, development, etc.
	Version uint   `json:"version"` // 1, 2, 3, etc.
}

type LLM struct {
	ClientID    ulid.ULID      `json:"client_id"`              // The ID of the inference client
	Slug        string         `json:"slug"`                   // The slug of the model
	ModelParams map[string]any `json:"model_params,omitempty"` // The parameters for the model
}

type Prompt struct {
	Index    uint                `json:"index"`    // prompt order in the sequence
	Role     enum.RoleType       `json:"role"`     // prompt role (user, assistant, system)
	Template string              `json:"template"` // prompt template
	Renderer enum.TemplateFormat `json:"renderer"` // prompt template format (f-string, jinja, go)
}

type AvailableCapabilities struct {
	ClientID  ulid.ULID `json:"client_id,omitempty"` // The ID of the MCP client
	Tools     []string  `json:"tools,omitempty"`     // The tools enabled for the task
	Resources []string  `json:"resources,omitempty"` // The resources enabled for the task
	Prompts   []string  `json:"prompts,omitempty"`   // The prompts enabled for the task
}
