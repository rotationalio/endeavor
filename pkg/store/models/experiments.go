package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

// An Experiment is a fixed configuration of prompt templates, model, and parameters
// in order to evaluate the performance of a task. In general, an experiment's
// configuration should not be modified in order to maintain the integrity of the
// results. Instead, a new experiment is created with a different configuration.
// Experiments can be promoted to a production state after feedback is provided.
type Experiment struct {
	BaseModel
	Name                   string                  // Name of the experiment
	Slug                   string                  // Slug for reference in URLs
	Status                 enum.ExperimentStatus   // Status of the experiment (e.g. draft, ready, active, archived)
	TaskID                 ulid.ULID               // The ID of the task this experiment belongs to
	LLMID                  ulid.ULID               // The ID of the model used in this experiment
	Prompts                Prompts                 // Prompts used for the experiment
	ModelParams            ModelParameters         // Parameters passed to the model
	TestCases              int64                   // The number of test cases associated with the experiment
	AvailableCapabilities  *ExperimentCapabilities // MCP capabilities available to the experiment
	runs                   []*Run                  // The runs associated with this experiment
	associatedCapabilities *CapabilityAssociations // The associations for the AvailableCapabilities field

}

type ExperimentPage struct {
	Page
	Experiments []*Experiment
}

var _ Model = (*Experiment)(nil)

//===========================================================================
// Database Methods
//===========================================================================

// Prepare updates the ID and timestamps of the base model and also updates the slug.
func (e *Experiment) Prepare() (created bool, err error) {
	if e.Slug == "" && e.Name != "" {
		e.Slug = slugify.Slugify(e.Name)
	}
	return e.BaseModel.Prepare()
}

func (e *Experiment) ListScan(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.Name,
		&e.Slug,
		&e.Status,
		&e.TaskID,
		&e.LLMID,
		&e.Prompts,
		&e.ModelParams,
		&e.Created,
		&e.Modified,
		&e.TestCases,
	)
}

func (e *Experiment) Scan(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.Name,
		&e.Slug,
		&e.Status,
		&e.TaskID,
		&e.LLMID,
		&e.Prompts,
		&e.ModelParams,
		&e.Created,
		&e.Modified,
		&e.AvailableCapabilities,
		&e.TestCases,
	)
}

func (e *Experiment) Params() []any {
	return []any{
		e.ID,
		e.Name,
		e.Slug,
		e.Status,
		e.TaskID,
		e.LLMID,
		e.Prompts,
		e.ModelParams,
		e.Created,
		e.Modified,
		e.AvailableCapabilities,
	}
}

func (e *Experiment) UpdateParams() []any {
	return []any{
		e.Name,
		e.Slug,
		e.Status,
		e.LLMID,
		e.Prompts,
		e.ModelParams,
		e.Modified,
		e.AvailableCapabilities,
		e.ID,
	}
}

//===========================================================================
// Helper Methods
//===========================================================================

// IsRunnable returns true if the experiment is in a state that allows it to be run and
// if it has the required properties set to execute a run. If an experiment is not runnable,
// an error is returned that describes why the experiment cannot be run.
func (e *Experiment) IsRunnable() (bool, error) {
	if e.Status != enum.ExperimentStatusReady {
		return false, errors.ErrNotRunnableState
	}

	if e.LLMID.IsZero() {
		return false, errors.ErrMissingLLM
	}

	// TODO: process prompts to determine if they wil work with test case context.
	if len(e.Prompts) == 0 {
		return false, errors.ErrMissingPrompts
	}

	// TODO: determine if there are any test cases associated with the task.

	return true, nil
}

//===========================================================================
// Associations
//===========================================================================

// Returns the latest run for the experiment, or nil if there are no runs.
// TODO: make sure the run is loaded by the database
func (e *Experiment) CurrentRun() *Run {
	if len(e.runs) == 0 {
		return nil
	}

	// NOTE: this assumes runs are sorted by Created descending.
	return e.runs[0]
}

func (e *Experiment) SetAssociatedCapabilities(capabilities *CapabilityAssociations) {
	e.associatedCapabilities = capabilities
}

func (e *Experiment) AssociatedCapabilities() *CapabilityAssociations {
	return e.associatedCapabilities
}

//===========================================================================
// Experiment MCP Capabilities
//===========================================================================

// MCP Capabilities that are enabled/available for generation runs.
type ExperimentCapabilities struct {
	Integration ulid.ULID   `json:"integration,omitempty"`
	Tools       []ulid.ULID `json:"tools,omitempty"`
	Resources   []ulid.ULID `json:"resources,omitempty"`
	Prompts     []ulid.ULID `json:"prompts,omitempty"`
}

func (c *ExperimentCapabilities) Scan(src any) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), c)
	case []byte:
		return json.Unmarshal(v, c)
	}

	return fmt.Errorf("cannot scan %T into experiment capabilities object", src)
}

func (c *ExperimentCapabilities) Value() (driver.Value, error) {
	return json.Marshal(c)
}

func (c *ExperimentCapabilities) IsZero() bool {
	return c == nil || c.Integration.IsZero()
}

// Associations intended to match the [ExperimentCapabilities] structure.
type CapabilityAssociations struct {
	Integration *Integration
	Tools       []*MCPTool
	Resources   []*MCPResource
	Prompts     []*MCPPrompt
}

// Appends an [MCPTool] to the Tools slice.
func (a *CapabilityAssociations) AppendTool(tool *MCPTool) {
	a.Tools = append(a.Tools, tool)
}

// Appends an [MCPResource] to the Resources slice.
func (a *CapabilityAssociations) AppendResource(resource *MCPResource) {
	a.Resources = append(a.Resources, resource)
}

// Appends an [MCPPrompt] to the Prompts slice.
func (a *CapabilityAssociations) AppendPrompt(prompt *MCPPrompt) {
	a.Prompts = append(a.Prompts, prompt)
}
