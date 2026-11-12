package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/prompts/templates"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/provider/catalog"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
)

//=============================================================================
// Experiment
//=============================================================================

// Experiment is a persisted experiment configuration row.
type Experiment struct {
	tidal.BaseModel
	Name           string
	Slug           string
	Description    sql.NullString
	Status         enum.ExperimentStatus
	TaskID         ulid.ULID
	UsageID        ulid.NullULID
	ModelID        ulid.NullULID
	ModelName      sql.NullString
	ContextType    sql.NullString
	InputTypes     fields.NullStringArray
	InputModality  modality.Modality
	InputSchemaID  ulid.NullULID
	OutputTypes    fields.NullStringArray
	OutputModality modality.Modality
	OutputSchemaID ulid.NullULID
	Renderer       render.Type
	Prompts        fields.NullJSONB
	Parameters     fields.NullJSONB

	// Associations
	Info         *ExperimentInfo
	Capabilities *ExperimentCapabilities

	// TODO: Load these associations on detail retrieval.
	Usage        *Usage
	Task         *Task
	Model        *Model
	InputSchema  *Schema
	OutputSchema *Schema
}

type EvaluationSummary struct {
	Metrics      []*Metric
	Generations  []*Generation
	MetricScores map[ulid.ULID][]*ScoreSummary
}

type ExperimentInfo struct {
	TestCaseCount sql.NullInt64
}

// ExperimentCapabilities is the set of MCP capabilities selected by an
// experiment.
type ExperimentCapabilities []*ExperimentCapability

// ExperimentCapability identifies an MCP capability selected by an
// experiment.
type ExperimentCapability struct {
	Type resource.Resource
	ID   ulid.ULID
}

// Check if any of the capabilities are tools for validation checking.
func (e *ExperimentCapabilities) HasTool() bool {
	if e == nil {
		return false
	}

	for _, capability := range *e {
		if capability.Type == resource.IntegrationTool {
			return true
		}
	}
	return false
}

var (
	_ tidal.Model     = (*Experiment)(nil)
	_ tidal.Preparer  = (*Experiment)(nil)
	_ tidal.Validator = (*Experiment)(nil)
)

var experimentFields = [20]string{
	"id",
	"name",
	"slug",
	"description",
	"status",
	"task_id",
	"usage_id",
	"model_id",
	"context_type",
	"input_types",
	"input_modality",
	"input_schema_id",
	"output_types",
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
		&e.Description,
		&e.Status,
		&e.TaskID,
		&e.UsageID,
		&e.ModelID,
		&e.ContextType,
		&e.InputTypes,
		&e.InputModality,
		&e.InputSchemaID,
		&e.OutputTypes,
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
			{Name: "description", Value: e.Description},
			{Name: "status", Value: e.Status},
			{Name: "usage_id", Value: e.UsageID},
			{Name: "model_id", Value: e.ModelID},
			{Name: "context_type", Value: e.ContextType},
			{Name: "input_types", Value: e.InputTypes},
			{Name: "input_modality", Value: e.InputModality},
			{Name: "input_schema_id", Value: e.InputSchemaID},
			{Name: "output_types", Value: e.OutputTypes},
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
			{Name: "description", Value: e.Description},
			{Name: "status", Value: e.Status},
			{Name: "task_id", Value: e.TaskID},
			{Name: "usage_id", Value: e.UsageID},
			{Name: "model_id", Value: e.ModelID},
			{Name: "context_type", Value: e.ContextType},
			{Name: "input_types", Value: e.InputTypes},
			{Name: "input_modality", Value: e.InputModality},
			{Name: "input_schema_id", Value: e.InputSchemaID},
			{Name: "output_types", Value: e.OutputTypes},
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
		requireMaxLength(e.Name, maxVarchar256),
		requireMaxLength(e.Slug, maxVarchar256),
	)
}

// Return the experiment's parameters.
func (e *Experiment) ParameterValues() (params map[string]any, err error) {
	if !e.Parameters.Valid {
		return nil, nil
	}

	if err = json.Unmarshal(e.Parameters.JSONB, &params); err != nil {
		return nil, err
	}
	return params, nil
}

// Validate a model against the experiment configuration.
func (e *Experiment) ValidateModel(model *Model) (err error) {
	// Must support input and output modalities.
	if err = model.ValidateModalities(e.InputModality, e.OutputModality); err != nil {
		return err
	}

	// Validate model parameters.
	var experimentParams map[string]any
	if experimentParams, err = e.ParameterValues(); err != nil {
		return err
	}

	if experimentParams == nil {
		return nil
	}

	var modelParams map[string]catalog.Parameter
	if modelParams, err = model.ParameterValues(); err != nil {
		return err
	}

	var unsupported []string
	for name := range experimentParams {
		// TODO: Validate parameter values.
		if _, ok := modelParams[name]; !ok {
			unsupported = append(unsupported, name)
		}
	}

	if len(unsupported) > 0 {
		names := strings.Join(unsupported, ", ")
		return fmt.Errorf("experiment parameters are not supported by the model: %s", names)
	}

	return nil
}

const (
	cloneTimeLayout = "Jan 2, 2006 at 3:04pm (MST)"
)

// Returns a copy of the experiment with values updated to avoid conflicts in the
// database. Generally speaking, the user will clone, then edit the experiment.
// NOTE: Does not clone m2m associations or create a new usage record.
func (e *Experiment) Clone() *Experiment {
	clone := &Experiment{
		Name:           e.Name + " (Cloned on " + time.Now().Format(cloneTimeLayout) + ")",
		Description:    sql.NullString{String: e.Description.String + " (Cloned on " + time.Now().Format(cloneTimeLayout) + ")", Valid: true},
		Slug:           "",
		Status:         enum.ExperimentStatusDraft,
		TaskID:         e.TaskID,
		ModelID:        e.ModelID,
		ContextType:    e.ContextType,
		InputTypes:     e.InputTypes,
		InputModality:  e.InputModality,
		InputSchemaID:  e.InputSchemaID,
		OutputTypes:    e.OutputTypes,
		OutputModality: e.OutputModality,
		OutputSchemaID: e.OutputSchemaID,
		Renderer:       e.Renderer,
		Prompts:        e.Prompts,
		Parameters:     e.Parameters,
	}
	return clone
}

// HorizonLoader retrieves the Task, Model, and schema associations used by
// [Experiment.Horizon].
type HorizonLoader interface {
	RetrieveTask(ulidOrSlug any) (*Task, error)
	RetrieveModel(ulidOrSlug any) (*Model, error)
	RetrieveSchema(ulidOrSlug any) (*Schema, error)
}

// AttachHorizon loads the Task, Model, and schema associations used by
// [Experiment.Horizon]. The experiment must have a model; otherwise
// [errors.ErrMissingModel] is returned.
func (e *Experiment) AttachHorizon(loader HorizonLoader) (err error) {
	if e == nil {
		return errors.ErrMissingModel
	}

	if e.Task == nil && !e.TaskID.IsZero() {
		if e.Task, err = loader.RetrieveTask(e.TaskID); err != nil {
			return err
		}
	}

	if e.Model == nil {
		if !e.ModelID.Valid || e.ModelID.ULID.IsZero() {
			return errors.ErrMissingModel
		}
		if e.Model, err = loader.RetrieveModel(e.ModelID.ULID); err != nil {
			return err
		}
	}

	if e.InputSchema == nil && e.InputSchemaID.Valid && !e.InputSchemaID.ULID.IsZero() {
		if e.InputSchema, err = loader.RetrieveSchema(e.InputSchemaID.ULID); err != nil {
			return err
		}
	}

	if e.OutputSchema == nil && e.OutputSchemaID.Valid && !e.OutputSchemaID.ULID.IsZero() {
		if e.OutputSchema, err = loader.RetrieveSchema(e.OutputSchemaID.ULID); err != nil {
			return err
		}
	}

	return nil
}

// Converts stored prompt JSON into Horizon templates. It accepts both the
// legacy "template" field and the current "content" field.
func DecodeExperimentPrompts(data []byte) (templates.Templates, error) {
	var stored []*struct {
		Index    uint            `json:"index"`
		Role     prompts.Role    `json:"role"`
		Content  json.RawMessage `json:"content"`
		Template json.RawMessage `json:"template"`
		Renderer render.Type     `json:"renderer"`
	}
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, fmt.Errorf("decode experiment prompts: %w", err)
	}

	out := make(templates.Templates, len(stored))
	for i, prompt := range stored {
		if prompt == nil {
			continue
		}

		content := prompt.Content
		if len(content) == 0 {
			content = prompt.Template
		}

		var text string
		if len(content) > 0 {
			if err := json.Unmarshal(content, &text); err != nil {
				return nil, fmt.Errorf("decode experiment prompt %d content: %w", i, err)
			}
		}

		out[i] = &templates.Template{
			Index:    prompt.Index,
			Role:     prompt.Role,
			Content:  text,
			Renderer: prompt.Renderer,
		}
	}
	return out, nil
}

// Horizon converts the experiment into a frozen Horizon task for execution and
// release snapshots. The experiment's associated Model must be loaded so the
// provider model slug is copied onto the task.
func (e *Experiment) Horizon() (*task.Task, error) {

	// Always use the experiment ID to populate the horizon task ID.
	// Task Releases will get their own own IDs to link back to the database.
	task := &task.Task{
		ID:           e.ID,
		Input:        &schema.Input{Modality: e.InputModality},
		Output:       &schema.Output{Modality: e.OutputModality},
		Model:        task.Model{},
		Prompts:      templates.Templates{},
		Provider:     nil,
		Capabilities: []capabilities.Name{},
	}

	// Use the task description, name, and slug to populate the horizon task, falling
	// back to the experiment description, name, and slug if it is not available.
	// NOTE: semantic versioning is only set for task releases, not experiments.
	if e.Task != nil {
		task.Slug = e.Task.Slug
		task.Name = e.Task.Name
		task.Description = e.Task.Description.String
	} else {
		task.Slug = e.Slug
		task.Name = e.Name
		task.Description = e.Description.String
	}

	if e.InputSchema != nil {
		task.Input = &schema.Input{
			Modality: e.InputModality,
			Schema:   e.InputSchema.Horizon(),
		}

	}
	if e.ContextType.Valid {
		task.Input.Context = mime.Type(e.ContextType.String)
	}

	if e.OutputSchema != nil {
		task.Output = &schema.Output{
			Modality: e.OutputModality,
			Schema:   e.OutputSchema.Horizon(),
		}
	}

	if e.Model == nil || strings.TrimSpace(e.Model.Slug) == "" {
		return nil, errors.ErrMissingModel
	}
	task.Model.Slug = e.Model.Slug
	if e.Model.ProviderID.Valid {
		task.Provider = &provider.Config{ID: e.Model.ProviderID.ULID}
	}
	if e.Parameters.Valid {
		if err := e.Parameters.JSONB.UnmarshalTo(&task.Model.Parameters); err != nil {
			return nil, fmt.Errorf("decode experiment model parameters: %w", err)
		}
	}

	// NOTE: Prompts should never be nil otherwise horizon will not execute.
	// NOTE: we expect that the prompts are serialized as horizon Prompt objects by default.
	if e.Prompts.Valid {
		prompts, err := DecodeExperimentPrompts(e.Prompts.JSONB)
		if err != nil {
			return nil, err
		}
		task.Prompts = prompts
	}

	if err := execution.Stamp(task, execution.Experiment); err != nil {
		return nil, err
	}
	return task, nil
}

//============================================================================
// ExperimentInfo
//============================================================================

func (i *ExperimentInfo) Scan(scanner tidal.Scanner) error {
	return scanner.Scan(&i.TestCaseCount)
}

//=============================================================================
// ExperimentTestCase
//=============================================================================

// ExperimentTestCase associates an experiment with a test case version and generated output.
type ExperimentTestCase struct {
	ExperimentID      ulid.ULID
	TestCaseVersionID ulid.ULID
	GenerationID      ulid.NullULID
	RadishID          sql.NullInt64
	Status            status.Status
	Created           fields.Timestamp
	Modified          fields.Timestamp

	// Associated models that are fetched on RetrieveExperimentTestCase
	Experiment      *Experiment
	TestCase        *TestCase // NOTE: if thi sis retrieved on TestCaseVersion, then we should remove this
	TestCaseVersion *TestCaseVersion
}

var (
	_ tidal.Model    = (*ExperimentTestCase)(nil)
	_ tidal.Preparer = (*ExperimentTestCase)(nil)
)

var experimentTestCaseFields = [7]string{
	"experiment_id",
	"test_case_version_id",
	"generation_id",
	"radish_id",
	"status",
	"created",
	"modified",
}

func (e *ExperimentTestCase) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&e.ExperimentID,
		&e.TestCaseVersionID,
		&e.GenerationID,
		&e.RadishID,
		&e.Status,
		&e.Created,
		&e.Modified,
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
			{Name: "radish_id", Value: e.RadishID},
			{Name: "status", Value: e.Status},
			{Name: "experiment_id", Value: e.ExperimentID},
			{Name: "modified", Value: e.Modified},
			{Name: "test_case_version_id", Value: e.TestCaseVersionID},
		}
	default:
		return []sql.NamedArg{
			{Name: "experiment_id", Value: e.ExperimentID},
			{Name: "test_case_version_id", Value: e.TestCaseVersionID},
			{Name: "generation_id", Value: e.GenerationID},
			{Name: "radish_id", Value: e.RadishID},
			{Name: "status", Value: e.Status},
			{Name: "created", Value: e.Created},
			{Name: "modified", Value: e.Modified},
		}
	}
}

func (e *ExperimentTestCase) Prepare(op tidal.Operation) {
	switch op {
	case tidal.Create:
		e.Created = fields.TimeNow()
		e.Modified = e.Created
	case tidal.Update:
		e.Modified = fields.TimeNow()
	}

	if e.Status == status.Unknown {
		e.Status = status.Pending
	}
}

func (e *ExperimentTestCase) Clone(experimentID ulid.ULID) *ExperimentTestCase {
	return &ExperimentTestCase{
		ExperimentID:      experimentID,
		TestCaseVersionID: e.TestCaseVersionID,
		GenerationID:      ulid.NullULID{Valid: false},
		Created:           fields.TimeNow(),
	}
}

//=============================================================================
// ExperimentPrompt
//=============================================================================

// ExperimentPrompt associates an experiment with an MCP prompt.
type ExperimentPrompt struct {
	ExperimentID ulid.ULID
	PromptID     ulid.ULID
	Created      fields.Timestamp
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
		e.Created = fields.TimeNow()
	}
}

func (e *ExperimentPrompt) Clone(experimentID ulid.ULID) *ExperimentPrompt {
	return &ExperimentPrompt{
		ExperimentID: experimentID,
		PromptID:     e.PromptID,
		Created:      fields.TimeNow(),
	}
}

//=============================================================================
// ExperimentResource
//=============================================================================

// ExperimentResource associates an experiment with an MCP resource.
type ExperimentResource struct {
	ExperimentID ulid.ULID
	ResourceID   ulid.ULID
	Created      fields.Timestamp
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
		e.Created = fields.TimeNow()
	}
}

func (e *ExperimentResource) Clone(experimentID ulid.ULID) *ExperimentResource {
	return &ExperimentResource{
		ExperimentID: experimentID,
		ResourceID:   e.ResourceID,
		Created:      fields.TimeNow(),
	}
}

//=============================================================================
// ExperimentTool
//=============================================================================

// ExperimentTool associates an experiment with an MCP tool.
type ExperimentTool struct {
	ExperimentID ulid.ULID
	ToolID       ulid.ULID
	Created      fields.Timestamp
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
		e.Created = fields.TimeNow()
	}
}

func (e *ExperimentTool) Clone(experimentID ulid.ULID) *ExperimentTool {
	return &ExperimentTool{
		ExperimentID: experimentID,
		ToolID:       e.ToolID,
		Created:      fields.TimeNow(),
	}
}

//=============================================================================
// Equality and Comparison
//=============================================================================

// Compare provides a stable total ordering over all persisted Experiment fields.
func (e *Experiment) Compare(other *Experiment) int {
	if e == nil || other == nil {
		if e == other {
			return 0
		}
		if e == nil {
			return -1
		}
		return 1
	}
	if c := e.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(e.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(e.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(e.Description, other.Description); c != 0 {
		return c
	}
	if c := CompareInt64(int64(e.Status), int64(other.Status)); c != 0 {
		return c
	}
	if c := e.TaskID.Compare(other.TaskID); c != 0 {
		return c
	}
	if c := CompareNullULID(e.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := CompareNullULID(e.ModelID, other.ModelID); c != 0 {
		return c
	}
	if c := CompareNullString(e.ContextType, other.ContextType); c != 0 {
		return c
	}
	if c := CompareNullStringArray(e.InputTypes, other.InputTypes); c != 0 {
		return c
	}
	if c := CompareInt64(int64(e.InputModality), int64(other.InputModality)); c != 0 {
		return c
	}
	if c := CompareNullULID(e.InputSchemaID, other.InputSchemaID); c != 0 {
		return c
	}
	if c := CompareNullStringArray(e.OutputTypes, other.OutputTypes); c != 0 {
		return c
	}
	if c := CompareInt64(int64(e.OutputModality), int64(other.OutputModality)); c != 0 {
		return c
	}
	if c := CompareNullULID(e.OutputSchemaID, other.OutputSchemaID); c != 0 {
		return c
	}
	if c := CompareInt64(int64(e.Renderer), int64(other.Renderer)); c != 0 {
		return c
	}
	if c := CompareNullJSONB(e.Prompts, other.Prompts); c != 0 {
		return c
	}
	if c := CompareNullJSONB(e.Parameters, other.Parameters); c != 0 {
		return c
	}
	if c := e.Created.Compare(other.Created); c != 0 {
		return c
	}
	return e.Modified.Compare(other.Modified)
}

// Equal reports whether two Experiment values are field-for-field identical.
func (e *Experiment) Equal(other *Experiment) bool {
	if e == nil || other == nil {
		return e == other
	}
	return e.BaseModel.Equal(other.BaseModel) &&
		e.Name == other.Name &&
		e.Slug == other.Slug &&
		e.Status == other.Status &&
		e.TaskID == other.TaskID &&
		CompareNullULID(e.UsageID, other.UsageID) == 0 &&
		CompareNullULID(e.ModelID, other.ModelID) == 0 &&
		CompareNullString(e.ContextType, other.ContextType) == 0 &&
		CompareNullStringArray(e.InputTypes, other.InputTypes) == 0 &&
		e.InputModality == other.InputModality &&
		CompareNullULID(e.InputSchemaID, other.InputSchemaID) == 0 &&
		CompareNullStringArray(e.OutputTypes, other.OutputTypes) == 0 &&
		e.OutputModality == other.OutputModality &&
		CompareNullULID(e.OutputSchemaID, other.OutputSchemaID) == 0 &&
		e.Renderer == other.Renderer &&
		e.Prompts.Equal(other.Prompts) &&
		e.Parameters.Equal(other.Parameters)
}

// Equal reports whether two ExperimentInfo values have the same aggregated fields.
func (ei *ExperimentInfo) Equal(other *ExperimentInfo) bool {
	if ei == nil || other == nil {
		return ei == other
	}
	return ei.TestCaseCount == other.TestCaseCount
}

// Compare provides a stable total ordering over all persisted ExperimentTestCase fields.
func (e *ExperimentTestCase) Compare(other *ExperimentTestCase) int {
	if e == nil || other == nil {
		if e == other {
			return 0
		}
		if e == nil {
			return -1
		}
		return 1
	}

	if c := e.ExperimentID.Compare(other.ExperimentID); c != 0 {
		return c
	}
	if c := e.TestCaseVersionID.Compare(other.TestCaseVersionID); c != 0 {
		return c
	}
	if c := CompareNullULID(e.GenerationID, other.GenerationID); c != 0 {
		return c
	}
	return e.Created.Compare(other.Created)
}

// Equal reports whether two ExperimentTestCase values are field-for-field identical.
func (e *ExperimentTestCase) Equal(other *ExperimentTestCase) bool {
	if e == nil || other == nil {
		return e == other
	}
	return e.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted ExperimentPrompt fields.
func (e *ExperimentPrompt) Compare(other *ExperimentPrompt) int {
	if e == nil || other == nil {
		if e == other {
			return 0
		}
		if e == nil {
			return -1
		}
		return 1
	}

	if c := e.ExperimentID.Compare(other.ExperimentID); c != 0 {
		return c
	}
	if c := e.PromptID.Compare(other.PromptID); c != 0 {
		return c
	}
	return e.Created.Compare(other.Created)
}

// Equal reports whether two ExperimentPrompt values are field-for-field identical.
func (e *ExperimentPrompt) Equal(other *ExperimentPrompt) bool {
	if e == nil || other == nil {
		return e == other
	}
	return e.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted ExperimentResource fields.
func (e *ExperimentResource) Compare(other *ExperimentResource) int {
	if e == nil || other == nil {
		if e == other {
			return 0
		}
		if e == nil {
			return -1
		}
		return 1
	}

	if c := e.ExperimentID.Compare(other.ExperimentID); c != 0 {
		return c
	}
	if c := e.ResourceID.Compare(other.ResourceID); c != 0 {
		return c
	}
	return e.Created.Compare(other.Created)
}

// Equal reports whether two ExperimentResource values are field-for-field identical.
func (e *ExperimentResource) Equal(other *ExperimentResource) bool {
	if e == nil || other == nil {
		return e == other
	}
	return e.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted ExperimentTool fields.
func (e *ExperimentTool) Compare(other *ExperimentTool) int {
	if e == nil || other == nil {
		if e == other {
			return 0
		}
		if e == nil {
			return -1
		}
		return 1
	}

	if c := e.ExperimentID.Compare(other.ExperimentID); c != 0 {
		return c
	}
	if c := e.ToolID.Compare(other.ToolID); c != 0 {
		return c
	}
	return e.Created.Compare(other.Created)
}

// Equal reports whether two ExperimentTool values are field-for-field identical.
func (e *ExperimentTool) Equal(other *ExperimentTool) bool {
	if e == nil || other == nil {
		return e == other
	}
	return e.Compare(other) == 0
}

// Returns true if the experiment can be exported to Horizon.
func (e *Experiment) IsExportable() bool {
	return e.Status == enum.ExperimentStatusReview || e.Status == enum.ExperimentStatusCompleted
}

//============================================================================
// Resource and Identifiers
//============================================================================

func (e *Experiment) Resource() resource.Resource {
	return resource.Experiment
}

func (e *Experiment) Identifiers() []sql.NamedArg {
	if !e.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: e.ID},
		}
	}

	if e.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: e.Slug},
		}
	}

	// Store should return an error if no identifier is provided.
	return nil
}

func (e *Experiment) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		e.ID = id
	case string:
		e.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}
