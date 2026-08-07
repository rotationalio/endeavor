package horizon

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// A JSON object is a map of string keys to any values.
type JSON map[string]any

//============================================================================
// Detailed Task Data Definitions
//============================================================================

// A collection of [Task]s.
type Tasks []Task

// A single, independent unit of work that can be executed, including all of the
// necessary inputs, outputs, clients, capabilities, and other configuration.
type Task struct {
	ID           ulid.ULID        `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`                            // The ID of the task
	Slug         string           `json:"slug" yaml:"slug" msg:"slug"`                                                    // The slug of the task
	Name         string           `json:"name" yaml:"name" msg:"name"`                                                    // The name of the task
	Description  string           `json:"description,omitempty" yaml:"description,omitempty" msg:"description,omitempty"` // The description of the task
	Version      semver.Version   `json:"version" yaml:"version" msg:"version"`                                           // The version of the task
	Modalities   *Modalities      `json:"modalities" yaml:"modalities" msg:"modalities"`
	Input        *Schema          `json:"input,omitempty" yaml:"input,omitempty" msg:"input,omitempty"`                      // The input schema of the task
	Output       *Schema          `json:"output" yaml:"output" msg:"output"`                                                 // The output type of the task
	Model        Model            `json:"model" yaml:"model" msg:"model"`                                                    // The Model used for the task
	Prompts      Prompts          `json:"prompts" yaml:"prompts" msg:"prompts"`                                              // The prompts used for the task
	Capabilities *Capabilities    `json:"capabilities,omitempty" yaml:"capabilities,omitempty" msg:"capabilities,omitempty"` // The capabilities enabled for the task
	Provider     *config.Provider `json:"provider,omitempty" yaml:"provider,omitempty" msg:"provider,omitempty"`             // The inference provider used for the task
}

// Validate checks the fields required by the execution pipeline before a task is
// registered or executed.
func (t *Task) Validate() error {
	if t == nil {
		return errors.ErrTaskRequired
	}
	if t.Modalities == nil {
		return errors.ErrTaskModalitiesRequired
	}
	return nil
}

// Defines the input and output modalities of a task as well as the media type of the
// context data (which should default to application/json).
// TODO: be more flexible with the context data type and allow for other media types.
type Modalities struct {
	Input   modality.Modality `json:"input" yaml:"input" msg:"input"`
	Output  modality.Modality `json:"output" yaml:"output" msg:"output"`
	Context media.Type        `json:"context" yaml:"context" msg:"context"`
}

// Defines an Model used for a task by slug and parameters.
type Model struct {
	Slug   string         `json:"slug" yaml:"slug" msg:"slug"`                                     // The slug of the model
	Params map[string]any `json:"params,omitempty" yaml:"params,omitempty" msg:"params,omitempty"` // The parameters for the model
}

// A collection of [Prompt]s.
type Prompts []Prompt

// A prompt is a single message sent to the LLM as part of a task.
type Prompt struct {
	Index    uint        `json:"index" yaml:"index" msg:"index"`          // prompt order in the sequence
	Role     Role        `json:"role" yaml:"role" msg:"role"`             // prompt role (user, assistant, system)
	Template string      `json:"template" yaml:"template" msg:"template"` // prompt template
	Renderer render.Type `json:"renderer" yaml:"renderer" msg:"renderer"` // prompt template format (f-string, jinja, go)
}

// Capabilities that can be used by the LLM during a task execution.
type Capabilities struct {
	Tools     []string `json:"tools,omitempty" yaml:"tools,omitempty" msg:"tools,omitempty"`             // The tools enabled for the task
	Resources []string `json:"resources,omitempty" yaml:"resources,omitempty" msg:"resources,omitempty"` // The resources enabled for the task
	Prompts   []string `json:"prompts,omitempty" yaml:"prompts,omitempty" msg:"prompts,omitempty"`       // The prompts enabled for the task
}

// Executes the task with the given input and runner, returning the result.
func (t *Task) Run(ctx context.Context, input *Input, runner Runner) (result *Result, err error) {
	return Run(ctx, input, t, runner)
}

// Returns true if the prompts are sorted by index, otherwise returns false.
// TODO: enforce prompt sorting by index rather than sorting input slices in the Render function.
func (p Prompts) IsSorted() bool {
	for i := range p {
		if i > 0 && p[i].Index < p[i-1].Index {
			return false
		}
	}
	return true
}
