package horizon

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/media"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

type JSON map[string]any

//============================================================================
// Detailed Task Data Definitions
//============================================================================

type Tasks []Task

type Task struct {
	ID           ulid.ULID       `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`                               // The ID of the task
	Slug         string          `json:"slug" yaml:"slug" msg:"slug"`                                                       // The slug of the task
	Name         string          `json:"name" yaml:"name" msg:"name"`                                                       // The name of the task
	Description  string          `json:"description,omitempty" yaml:"description,omitempty" msg:"description,omitempty"`    // The description of the task
	Version      semver.Version  `json:"version" yaml:"version" msg:"version"`                                              // The version of the task
	Input        Schema          `json:"input,omitempty" yaml:"input,omitempty" msg:"input,omitempty"`                      // The input schema of the task
	Output       Schema          `json:"output" yaml:"output" msg:"output"`                                                 // The output type of the task
	LLM          LLM             `json:"llm" yaml:"llm" msg:"llm"`                                                          // The LLM used for the task
	Prompts      Prompts         `json:"prompts" yaml:"prompts" msg:"prompts"`                                              // The prompts used for the task
	Clients      []client.Config `json:"clients,omitempty" yaml:"clients,omitempty" msg:"clients,omitempty"`                // The clients used for the task
	Capabilities *Capabilities   `json:"capabilities,omitempty" yaml:"capabilities,omitempty" msg:"capabilities,omitempty"` // The capabilities enabled for the task
}

type LLM struct {
	Slug   string         `json:"slug" yaml:"slug" msg:"slug"`                                     // The slug of the model
	Params map[string]any `json:"params,omitempty" yaml:"params,omitempty" msg:"params,omitempty"` // The parameters for the model
}

type Prompts []Prompt

type Prompt struct {
	Index    uint        `json:"index" yaml:"index" msg:"index"`          // prompt order in the sequence
	Role     Role        `json:"role" yaml:"role" msg:"role"`             // prompt role (user, assistant, system)
	Template string      `json:"template" yaml:"template" msg:"template"` // prompt template
	Renderer render.Type `json:"renderer" yaml:"renderer" msg:"renderer"` // prompt template format (f-string, jinja, go)
}

type Schema struct {
	Name        string         `json:"name,omitempty" yaml:"name,omitempty" msg:"name,omitempty"`                      // The name of the schema
	Description string         `json:"description,omitempty" yaml:"description,omitempty" msg:"description,omitempty"` // The description of the schema
	Strict      bool           `json:"strict,omitempty" yaml:"strict,omitempty" msg:"strict,omitempty"`                // Whether to enable strict schema adherence when generating the output
	MimeType    media.Type     `json:"mimetype" yaml:"mimetype" msg:"mimetype"`                                        // The MIME type of the schema
	Version     semver.Version `json:"version" yaml:"version" msg:"version"`                                           // The version of the schema
	URI         string         `json:"uri,omitempty" yaml:"uri,omitempty" msg:"uri,omitempty"`                         // The URI of the schema definition (usually JSON)
	Schema      string         `json:"schema,omitempty" yaml:"schema,omitempty" msg:"schema,omitempty"`                // The schema definition (usually JSON)
}

type Capabilities struct {
	Tools     []string `json:"tools,omitempty" yaml:"tools,omitempty" msg:"tools,omitempty"`             // The tools enabled for the task
	Resources []string `json:"resources,omitempty" yaml:"resources,omitempty" msg:"resources,omitempty"` // The resources enabled for the task
	Prompts   []string `json:"prompts,omitempty" yaml:"prompts,omitempty" msg:"prompts,omitempty"`       // The prompts enabled for the task
}

func (t *Task) Run(ctx context.Context, input *Input, runner Runner) (result *Result, err error) {
	return Run(ctx, input, t, runner)
}
