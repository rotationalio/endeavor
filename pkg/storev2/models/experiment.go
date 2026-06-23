package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

//=============================================================================
// Experiment
//=============================================================================

// Experiment is a persisted experiment configuration row.
type Experiment struct {
	tidal.BaseModel
	Name           string
	Slug           string
	Status         enum.ExperimentStatus
	TaskID         ulid.ULID
	UsageID        ulid.NullULID
	ModelID        ulid.ULID
	InputType      string
	InputModality  int16
	InputSchemaID  ulid.NullULID
	OutputType     string
	OutputModality int16
	OutputSchemaID ulid.NullULID
	Renderer       render.Type
	Prompts        fields.NullJSONB
	Parameters     fields.NullJSONB
}

var (
	_ tidal.Model     = (*Experiment)(nil)
	_ tidal.Preparer  = (*Experiment)(nil)
	_ tidal.Validator = (*Experiment)(nil)
)

var experimentFields = [18]string{
	"id",
	"name",
	"slug",
	"status",
	"task_id",
	"usage_id",
	"model_id",
	"input_type",
	"input_modality",
	"input_schema_id",
	"output_type",
	"output_modality",
	"output_schema_id",
	"renderer",
	"prompts",
	"parameters",
	"created",
	"modified",
}

func (e *Experiment) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.Name,
		&e.Slug,
		&e.Status,
		&e.TaskID,
		&e.UsageID,
		&e.ModelID,
		&e.InputType,
		&e.InputModality,
		&e.InputSchemaID,
		&e.OutputType,
		&e.OutputModality,
		&e.OutputSchemaID,
		&e.Renderer,
		&e.Prompts,
		&e.Parameters,
		&e.Created,
		&e.Modified,
	)
}

func (e *Experiment) Fields(_ tidal.Operation) []string {
	return experimentFields[:]
}

func (e *Experiment) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: e.Name},
			{Name: "slug", Value: e.Slug},
			{Name: "status", Value: e.Status},
			{Name: "usage_id", Value: e.UsageID},
			{Name: "model_id", Value: e.ModelID},
			{Name: "input_type", Value: e.InputType},
			{Name: "input_modality", Value: e.InputModality},
			{Name: "input_schema_id", Value: e.InputSchemaID},
			{Name: "output_type", Value: e.OutputType},
			{Name: "output_modality", Value: e.OutputModality},
			{Name: "output_schema_id", Value: e.OutputSchemaID},
			{Name: "renderer", Value: e.Renderer},
			{Name: "prompts", Value: e.Prompts},
			{Name: "parameters", Value: e.Parameters},
			{Name: "modified", Value: e.Modified},
			{Name: "id", Value: e.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: e.ID},
			{Name: "name", Value: e.Name},
			{Name: "slug", Value: e.Slug},
			{Name: "status", Value: e.Status},
			{Name: "task_id", Value: e.TaskID},
			{Name: "usage_id", Value: e.UsageID},
			{Name: "model_id", Value: e.ModelID},
			{Name: "input_type", Value: e.InputType},
			{Name: "input_modality", Value: e.InputModality},
			{Name: "input_schema_id", Value: e.InputSchemaID},
			{Name: "output_type", Value: e.OutputType},
			{Name: "output_modality", Value: e.OutputModality},
			{Name: "output_schema_id", Value: e.OutputSchemaID},
			{Name: "renderer", Value: e.Renderer},
			{Name: "prompts", Value: e.Prompts},
			{Name: "parameters", Value: e.Parameters},
			{Name: "created", Value: e.Created},
			{Name: "modified", Value: e.Modified},
		}
	}
}

func (e *Experiment) Prepare(op tidal.Operation) {
	e.BaseModel.Prepare(op)
	if e.Slug == "" && e.Name != "" {
		e.Slug = slugify.Slugify(e.Name)
	}
}

func (e *Experiment) Validate(op tidal.Operation) (err error) {
	if err = e.BaseModel.Validate(op); err != nil {
		return err
	}

	return joinValidation(err,
		requireSlugWhenName(e.Name, e.Slug),
		requireNonEmpty(e.Name),
		requireNonEmpty(e.Slug),
		requireNonEmpty(e.InputType),
		requireNonEmpty(e.OutputType),
		requireMaxLength(e.Name, maxVarchar256),
		requireMaxLength(e.Slug, maxVarchar256),
		requireMaxLength(e.InputType, maxVarchar256),
		requireMaxLength(e.OutputType, maxVarchar256),
	)
}

//=============================================================================
// ExperimentTestCase
//=============================================================================

// ExperimentTestCase associates an experiment with a test case version and generated output.
type ExperimentTestCase struct {
	ExperimentID      ulid.ULID
	TestCaseVersionID ulid.ULID
	GenerationID      ulid.NullULID
	Created           time.Time
}

var (
	_ tidal.Model    = (*ExperimentTestCase)(nil)
	_ tidal.Preparer = (*ExperimentTestCase)(nil)
)

var experimentTestCaseFields = [4]string{
	"experiment_id",
	"test_case_version_id",
	"generation_id",
	"created",
}

func (e *ExperimentTestCase) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&e.ExperimentID,
		&e.TestCaseVersionID,
		&e.GenerationID,
		&e.Created,
	)
}

func (e *ExperimentTestCase) Fields(_ tidal.Operation) []string {
	return experimentTestCaseFields[:]
}

func (e *ExperimentTestCase) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "generation_id", Value: e.GenerationID},
			{Name: "experiment_id", Value: e.ExperimentID},
			{Name: "test_case_version_id", Value: e.TestCaseVersionID},
		}
	default:
		return []sql.NamedArg{
			{Name: "experiment_id", Value: e.ExperimentID},
			{Name: "test_case_version_id", Value: e.TestCaseVersionID},
			{Name: "generation_id", Value: e.GenerationID},
			{Name: "created", Value: e.Created},
		}
	}
}

func (e *ExperimentTestCase) Prepare(op tidal.Operation) {
	if op == tidal.Create && e.Created.IsZero() {
		e.Created = time.Now().UTC()
	}
}

//=============================================================================
// ExperimentPrompt
//=============================================================================

// ExperimentPrompt associates an experiment with an MCP prompt.
type ExperimentPrompt struct {
	ExperimentID ulid.ULID
	PromptID     ulid.ULID
	Created      time.Time
}

var (
	_ tidal.Model    = (*ExperimentPrompt)(nil)
	_ tidal.Preparer = (*ExperimentPrompt)(nil)
)

var experimentPromptFields = [3]string{
	"experiment_id",
	"prompt_id",
	"created",
}

func (e *ExperimentPrompt) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(&e.ExperimentID, &e.PromptID, &e.Created)
}

func (e *ExperimentPrompt) Fields(_ tidal.Operation) []string {
	return experimentPromptFields[:]
}

func (e *ExperimentPrompt) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "experiment_id", Value: e.ExperimentID},
		{Name: "prompt_id", Value: e.PromptID},
		{Name: "created", Value: e.Created},
	}
}

func (e *ExperimentPrompt) Prepare(op tidal.Operation) {
	if op == tidal.Create && e.Created.IsZero() {
		e.Created = time.Now().UTC()
	}
}

//=============================================================================
// ExperimentResource
//=============================================================================

// ExperimentResource associates an experiment with an MCP resource.
type ExperimentResource struct {
	ExperimentID ulid.ULID
	ResourceID   ulid.ULID
	Created      time.Time
}

var (
	_ tidal.Model    = (*ExperimentResource)(nil)
	_ tidal.Preparer = (*ExperimentResource)(nil)
)

var experimentResourceFields = [3]string{
	"experiment_id",
	"resource_id",
	"created",
}

func (e *ExperimentResource) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(&e.ExperimentID, &e.ResourceID, &e.Created)
}

func (e *ExperimentResource) Fields(_ tidal.Operation) []string {
	return experimentResourceFields[:]
}

func (e *ExperimentResource) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "experiment_id", Value: e.ExperimentID},
		{Name: "resource_id", Value: e.ResourceID},
		{Name: "created", Value: e.Created},
	}
}

func (e *ExperimentResource) Prepare(op tidal.Operation) {
	if op == tidal.Create && e.Created.IsZero() {
		e.Created = time.Now().UTC()
	}
}

//=============================================================================
// ExperimentTool
//=============================================================================

// ExperimentTool associates an experiment with an MCP tool.
type ExperimentTool struct {
	ExperimentID ulid.ULID
	ToolID       ulid.ULID
	Created      time.Time
}

var (
	_ tidal.Model    = (*ExperimentTool)(nil)
	_ tidal.Preparer = (*ExperimentTool)(nil)
)

var experimentToolFields = [3]string{
	"experiment_id",
	"tool_id",
	"created",
}

func (e *ExperimentTool) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(&e.ExperimentID, &e.ToolID, &e.Created)
}

func (e *ExperimentTool) Fields(_ tidal.Operation) []string {
	return experimentToolFields[:]
}

func (e *ExperimentTool) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "experiment_id", Value: e.ExperimentID},
		{Name: "tool_id", Value: e.ToolID},
		{Name: "created", Value: e.Created},
	}
}

func (e *ExperimentTool) Prepare(op tidal.Operation) {
	if op == tidal.Create && e.Created.IsZero() {
		e.Created = time.Now().UTC()
	}
}
