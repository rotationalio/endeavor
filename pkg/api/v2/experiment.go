package api

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/render"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

type Experiment struct {
	DTO
	Name           string                `json:"name"`
	Slug           string                `json:"slug"`
	Description    string                `json:"description"`
	Status         enum.ExperimentStatus `json:"status"`
	ContextType    string                `json:"context_type"`
	InputTypes     []string              `json:"input_types"`
	InputModality  modality.Modality     `json:"input_modality"`
	OutputTypes    []string              `json:"output_types"`
	InputSchemaID  ulid.ULID             `json:"input_schema_id,omitzero"`
	InputSchema    *Schema               `json:"input_schema,omitzero,omitempty"`
	OutputModality modality.Modality     `json:"output_modality"`
	OutputSchemaID ulid.ULID             `json:"output_schema_id,omitzero"`
	OutputSchema   *Schema               `json:"output_schema,omitzero,omitempty"`
	ModelID        ulid.ULID             `json:"model_id,omitzero"`
	ModelName      string                `json:"model_name,omitzero"`
	Renderer       render.Type           `json:"renderer"`
	Prompts        []*Prompt             `json:"prompts"`
	Parameters     NestedJSON            `json:"parameters"`
	Usage          *Usage                `json:"usage,omitempty"`
	Info           *ExperimentInfo       `json:"info,omitempty"`
	// Capabilities are replaced on PUT; nil leaves them unchanged on PATCH.
	Capabilities *ExperimentCapabilities `json:"capabilities,omitempty"`
}

// ExperimentPatch is the PATCH request body. All fields are optional.
type ExperimentPatch struct {
	Name           *string                 `json:"name,omitempty"`
	Slug           *string                 `json:"slug,omitempty"`
	Description    *string                 `json:"description,omitempty"`
	Status         *enum.ExperimentStatus  `json:"status,omitempty"`
	ContextType    *string                 `json:"context_type,omitempty"`
	InputTypes     []string                `json:"input_types,omitempty"`
	InputModality  *modality.Modality      `json:"input_modality,omitempty"`
	OutputTypes    []string                `json:"output_types,omitempty"`
	InputSchemaID  PatchULID               `json:"input_schema_id,omitempty"`
	InputSchema    *Schema                 `json:"input_schema,omitempty"`
	OutputModality *modality.Modality      `json:"output_modality,omitempty"`
	OutputSchemaID PatchULID               `json:"output_schema_id,omitempty"`
	OutputSchema   *Schema                 `json:"output_schema,omitempty"`
	ModelID        PatchULID               `json:"model_id,omitempty"`
	ModelName      *string                 `json:"model_name,omitempty"`
	Renderer       *render.Type            `json:"renderer,omitempty"`
	Prompts        []*Prompt               `json:"prompts,omitempty"`
	Parameters     NestedJSON              `json:"parameters,omitempty"`
	Info           *ExperimentInfo         `json:"info,omitempty"`
	Capabilities   *ExperimentCapabilities `json:"capabilities,omitempty"`
}

type ExperimentList struct {
	TaskID      ulid.ULID     `json:"task_id,omitempty"`
	Page        *paging.Page  `json:"page"`
	Experiments []*Experiment `json:"experiments"`
}

type ExperimentListQuery struct {
	paging.PageQuery

	AgentIDs []ulid.ULID             `json:"agent_ids,omitempty" form:"agent_ids,parser=encoding.TextUnmarshaler"`
	TaskIDs  []ulid.ULID             `json:"task_ids,omitempty" form:"task_ids,parser=encoding.TextUnmarshaler"`
	Statuses []enum.ExperimentStatus `json:"status,omitempty" form:"status,parser=encoding.TextUnmarshaler"`

	CreatedAfter   time.Time `json:"created_after,omitzero" form:"created_after"`
	CreatedBefore  time.Time `json:"created_before,omitzero" form:"created_before"`
	ModifiedAfter  time.Time `json:"modified_after,omitzero" form:"modified_after"`
	ModifiedBefore time.Time `json:"modified_before,omitzero" form:"modified_before"`
}

// Filter converts Experiment list query parameters into a database filter.
func (q *ExperimentListQuery) Filter(defaultOrder ...string) *filter.Filter {
	f := q.PageQuery.Filter(defaultOrder...)

	// TODO: add AgentIDs filter once we can do a subquery with tidal.Filter.

	if len(q.TaskIDs) > 0 {
		f = f.And("task_id", filter.In, q.TaskIDs)
	}
	if len(q.Statuses) > 0 {
		f = f.And("status", filter.In, q.Statuses)
	}
	if !q.CreatedAfter.IsZero() {
		f = f.And("created", filter.Gte, q.CreatedAfter)
	}
	if !q.CreatedBefore.IsZero() {
		f = f.And("created", filter.Lte, q.CreatedBefore)
	}
	if !q.ModifiedAfter.IsZero() {
		f = f.And("modified", filter.Gte, q.ModifiedAfter)
	}
	if !q.ModifiedBefore.IsZero() {
		f = f.And("modified", filter.Lte, q.ModifiedBefore)
	}
	return f
}

type ExperimentInfo struct {
	TestCaseCount int64 `json:"test_case_count"`
}

// A list of references to the related capabilities.
type ExperimentCapabilities []*ExperimentCapability

// A reference to some capability provided by an integration.
type ExperimentCapability struct {
	Type resource.Resource `json:"type"`
	ID   ulid.ULID         `json:"id"`
}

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

// Converts [Experiment.Capabilities] to a [models.ExperimentCapabilities]. Returns
// nil if the reciever input is nil.
func (e *ExperimentCapabilities) Model() *models.ExperimentCapabilities {
	if e == nil {
		return nil
	}
	capabilities := make(models.ExperimentCapabilities, 0, len(*e))
	for _, capability := range *e {
		if capability == nil {
			continue
		}
		capabilities = append(capabilities, &models.ExperimentCapability{
			Type: capability.Type,
			ID:   capability.ID,
		})
	}
	return &capabilities
}

//============================================================================
// Input Types
//============================================================================

// ExperimentCreate defines the accepted fields for creating a new experiment.
type ExperimentCreate struct {
	TaskID         string            `json:"task_id" jsonschema:"ID of the task to create the experiment for."`
	Name           string            `json:"name" jsonschema:"Name of the experiment."`
	Slug           string            `json:"slug,omitempty" jsonschema:"Optional URL slug."`
	Description    string            `json:"description,omitempty" jsonschema:"Optional description of the experiment."`
	ContextType    string            `json:"context_type,omitempty" jsonschema:"Required mime type for text context, usually text/plain or application/json."`
	InputModality  modality.Modality `json:"input_modality" jsonschema:"Expected modalities for the input data, e.g. Text,Image"`
	InputSchemaID  ulid.ULID         `json:"input_schema_id,omitzero" jsonschema:"ID of the schema for the input."`
	InputSchema    *SchemaInput      `json:"input_schema,omitzero,omitempty" jsonschema:"Optional schema for the input context."`
	OutputModality modality.Modality `json:"output_modality" jsonschema:"Expected modalities for the output, e.g. Text,Image"`
	OutputSchemaID ulid.ULID         `json:"output_schema_id,omitzero" jsonschema:"ID of the schema for the output."`
	OutputSchema   *SchemaInput      `json:"output_schema,omitzero,omitempty" jsonschema:"Optional schema for the output."`
	ModelID        ulid.ULID         `json:"model_id,omitzero" jsonschema:"ID of the model to use for the experiment."`
	ModelName      string            `json:"model_name,omitzero" jsonschema:"Name of the model to use for the experiment."`
	Renderer       render.Type       `json:"renderer" jsonschema:"Renderer used to render prompts with the context, e.g. sprintf, jinja, go."`
	Prompts        []*Prompt         `json:"prompts" jsonschema:"Prompts for the experiment."`
	Parameters     NestedJSON        `json:"parameters,omitempty" jsonschema:"Optional model parameters as a JSON object, e.g. {\"max_tokens\":4096}."`
	// Capabilities are replaced on PUT; nil leaves them unchanged on PATCH.
	Capabilities *ExperimentCapabilities `json:"capabilities,omitempty" jsonschema:"Optional tool and model capabilities made available to the experiment."`
}

// Convert the create request into the API representation.
func (in ExperimentCreate) API() *Experiment {
	return &Experiment{
		Name:           in.Name,
		Slug:           in.Slug,
		Description:    in.Description,
		ContextType:    in.ContextType,
		InputModality:  in.InputModality,
		InputSchemaID:  in.InputSchemaID,
		InputSchema:    in.InputSchema.API(),
		OutputModality: in.OutputModality,
		OutputSchemaID: in.OutputSchemaID,
		OutputSchema:   in.OutputSchema.API(),
		ModelID:        in.ModelID,
		ModelName:      in.ModelName,
		Renderer:       in.Renderer,
		Prompts:        in.Prompts,
		Parameters:     in.Parameters,
		Capabilities:   in.Capabilities,
	}
}

// NewExperimentCapabilities converts model capability references to API
// capability references.
func NewExperimentCapabilities(capabilities *models.ExperimentCapabilities) *ExperimentCapabilities {
	if capabilities == nil {
		return nil
	}

	out := make(ExperimentCapabilities, 0, len(*capabilities))
	for _, capability := range *capabilities {
		if capability == nil {
			continue
		}
		out = append(out, &ExperimentCapability{
			Type: capability.Type,
			ID:   capability.ID,
		})
	}
	return &out
}

func NewExperiment(e *models.Experiment) *Experiment {
	if e == nil {
		return nil
	}

	out := &Experiment{
		DTO:            DTO{ID: e.ID, Created: e.Created.Time(), Modified: e.Modified.Time()},
		Name:           e.Name,
		Slug:           e.Slug,
		Description:    stringValue(e.Description),
		Status:         e.Status,
		ContextType:    stringValue(e.ContextType),
		InputTypes:     stringArrayValue(e.InputTypes),
		InputModality:  e.InputModality,
		InputSchemaID:  ulidValue(e.InputSchemaID),
		InputSchema:    NewSchema(e.InputSchema),
		OutputTypes:    stringArrayValue(e.OutputTypes),
		OutputModality: e.OutputModality,
		OutputSchemaID: ulidValue(e.OutputSchemaID),
		OutputSchema:   NewSchema(e.OutputSchema),
		ModelID:        ulidValue(e.ModelID),
		Renderer:       e.Renderer,
		Parameters:     jsonValue(e.Parameters),
		Usage:          NewUsage(e.Usage),
	}

	if e.Info != nil {
		out.Info = &ExperimentInfo{
			TestCaseCount: e.Info.TestCaseCount.Int64,
		}
	}

	out.Capabilities = NewExperimentCapabilities(e.Capabilities)

	if e.Model != nil {
		out.ModelName = e.Model.Name
	} else {
		out.ModelName = stringValue(e.ModelName)
	}

	// Ensure the prompts are serialized as Horizon types for the Horizon runner.
	out.Prompts, _ = UnmarshalHorizon(e.Prompts)

	// TODO: handle other associations as needed; see the models.Experiment TODOs

	return out
}

func NewExperimentList(experiments []*models.Experiment, query *paging.PageQuery) *ExperimentList {
	out := &ExperimentList{
		Page:        paging.NewPage(query),
		Experiments: make([]*Experiment, 0, len(experiments)),
	}
	for _, e := range experiments {
		if e == nil {
			continue
		}
		out.Experiments = append(out.Experiments, NewExperiment(e))
	}
	return out
}

func (e *Experiment) URL(deleted bool) string {
	switch {
	case deleted && !e.ID.IsZero():
		return "/v2/experiments/" + e.ID.String()
	case e.Slug != "":
		return "/v2/experiments/" + e.Slug
	case !e.ID.IsZero():
		return "/v2/experiments/" + e.ID.String()
	default:
		return "#undef"
	}
}

// Converts an API experiment into the store representation.
func (e *Experiment) Model() (out *models.Experiment, err error) {
	if e == nil {
		return nil, nil
	}

	e.Normalize()

	out = &models.Experiment{
		Name:           e.Name,
		Slug:           e.Slug,
		Description:    nullString(e.Description),
		Status:         e.Status,
		ContextType:    nullString(e.ContextType),
		InputTypes:     nullStringArray(e.InputTypes),
		InputModality:  e.InputModality,
		OutputTypes:    nullStringArray(e.OutputTypes),
		OutputModality: e.OutputModality,
		OutputSchemaID: nullULID(e.OutputSchemaID),
		InputSchemaID:  nullULID(e.InputSchemaID),
		ModelID:        nullULID(e.ModelID),
		ModelName:      nullString(e.ModelName),
		Renderer:       e.Renderer,
		Parameters:     nullJSON(e.Parameters),
		Capabilities:   e.Capabilities.Model(),
	}

	// Ensure prompts are serialized as Horizon types for the Horizon runner.
	out.Prompts, _ = MarshalHorizon(e.Prompts, e.Renderer)

	// TODO: handle other associations as needed; see the models.Experiment TODOs
	return out, nil
}

// Patch applies the PATCH body to the existing experiment model. Fields that are nil
// in the body are left unchanged. Configuration fields are only changed while the
// experiment is still in draft mode.
//
// TODO: move this to the database layer for better SQL performance.
func (p *ExperimentPatch) Patch(experiment *models.Experiment) (err error) {
	if p.Name != nil && *p.Name != "" {
		experiment.Name = *p.Name
	}
	if p.Slug != nil && *p.Slug != "" {
		experiment.Slug = *p.Slug
	}
	if p.Description != nil {
		experiment.Description = nullString(*p.Description)
	}

	// Handle other fields only if the status is still draft mode.
	if experiment.Status == enum.ExperimentStatusDraft {
		// Can only set the status to ready if it is currently in draft mode.
		if p.Status != nil && *p.Status != enum.ExperimentStatusUnknown {
			experiment.Status = *p.Status
		}

		// Set context type if the input modality is text.
		if p.ContextType != nil {
			experiment.ContextType = nullString(*p.ContextType)
		} else if p.InputModality != nil && !p.InputModality.IsZero() && !p.InputModality.IsText() {
			experiment.ContextType = nullString("")
		}
		if p.InputTypes != nil {
			experiment.InputTypes = nullStringArray(p.InputTypes)
		}
		if p.InputModality != nil {
			experiment.InputModality = *p.InputModality
		}
		if p.InputSchemaID.Set {
			experiment.InputSchemaID = p.InputSchemaID.Value
		}
		if p.OutputTypes != nil {
			experiment.OutputTypes = nullStringArray(p.OutputTypes)
		}
		if p.OutputModality != nil {
			experiment.OutputModality = *p.OutputModality
		}
		if p.OutputSchemaID.Set {
			experiment.OutputSchemaID = p.OutputSchemaID.Value
		}
		if p.ModelID.Set {
			experiment.ModelID = p.ModelID.Value
			if !p.ModelID.Value.Valid {
				// Parameters belong to the model, so clearing the model clears them too.
				experiment.Parameters = nullJSON(nil)
			}
		}
		if p.Renderer != nil && *p.Renderer != render.Unknown {
			experiment.Renderer = *p.Renderer
		}
		if p.Parameters != nil {
			experiment.Parameters = nullJSON(p.Parameters)
		}
		if p.Prompts != nil {
			experiment.Prompts, _ = MarshalHorizon(p.Prompts, experiment.Renderer)
		}
	}

	if p.Capabilities != nil {
		experiment.Capabilities = p.Capabilities.Model()
	}

	return nil
}

func (e *Experiment) Validate(method string) (err error) {
	e.Normalize()
	err = e.DTO.Validate(method)

	// Name is required on PUT requests but not on PATCH or POST requests.
	// On a POST request if there is no name, then a name will be generated.
	if e.Name == "" && method == http.MethodPut {
		err = validation.Error(err, validation.Missing("name"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	if e.Slug != "" {
		if verr := slugify.Validate(e.Slug); verr != nil {
			err = validation.Error(err, validation.Incorrect("slug", verr.Error()))
		}
	}

	// Status is read-only for users, except that "ready" is accepted because the frontend
	// sends it to start a run. All other statuses are managed by the system.
	if e.Status != enum.ExperimentStatusUnknown && e.Status != enum.ExperimentStatusReady {
		err = validation.Error(err, validation.ReadOnly("status"))
	}

	// Handle required fields on PUT requests only.
	if method == http.MethodPut {
		if e.InputModality.IsZero() {
			err = validation.Error(err, validation.Missing("input_modality"))
		}
		if e.InputModality.IsText() {
			if e.ContextType == "" {
				err = validation.Error(err, validation.Missing("context_type"))
			}

			if len(e.InputTypes) == 0 {
				err = validation.Error(err, validation.Missing("input_types"))
			}
		}
		if len(e.OutputTypes) == 0 {
			err = validation.Error(err, validation.Missing("output_types"))
		}
		if e.OutputModality.IsZero() {
			err = validation.Error(err, validation.Missing("output_modality"))
		}
		if e.Renderer == render.Unknown {
			err = validation.Error(err, validation.Missing("renderer"))
		}
		if len(e.Prompts) == 0 {
			err = validation.Error(err, validation.Missing("prompts"))
		}
	}

	// Usage should be a read-only field.
	if e.Usage != nil {
		err = validation.Error(err, validation.ReadOnly("usage"))
	}
	// All capabilities must be valid.
	if e.Capabilities != nil {
		for i, c := range *e.Capabilities {
			err = errors.ValidationError(err, c.Validate(i, method))
		}
	}

	return err
}

// Validate checks only the fields present in the PATCH body. It normalizes the body first.
func (p *ExperimentPatch) Validate() (err error) {
	if p == nil {
		return nil
	}
	p.Normalize()

	// Only fields that Patch applies are considered; Info, ModelName, and the
	// schema objects are not patched and therefore do not count as provided fields.
	if p.Name == nil && p.Slug == nil && p.Description == nil && p.Status == nil &&
		p.ContextType == nil && p.InputTypes == nil && p.InputModality == nil &&
		!p.InputSchemaID.Set && p.OutputTypes == nil && p.OutputModality == nil && !p.OutputSchemaID.Set &&
		!p.ModelID.Set && p.Renderer == nil && p.Prompts == nil &&
		p.Parameters.IsZero() && p.Capabilities == nil {
		err = errors.ValidationError(err, validation.Missing("experiment"))
	}

	if p.Name != nil && *p.Name == "" {
		err = errors.ValidationError(err, validation.Missing("name"))
	}
	if p.Slug != nil {
		if *p.Slug == "" {
			err = errors.ValidationError(err, validation.Missing("slug"))
		} else if serr := slugify.Validate(*p.Slug); serr != nil {
			err = errors.ValidationError(err, validation.Incorrect("slug", serr.Error()))
		}
	}

	// Status is read-only for users, except that "ready" is accepted because the frontend
	// sends it to start a run. All other statuses are managed by the system.
	if p.Status != nil && *p.Status != enum.ExperimentStatusUnknown && *p.Status != enum.ExperimentStatusReady {
		err = errors.ValidationError(err, validation.ReadOnly("status"))
	}

	// All capabilities must be valid.
	if p.Capabilities != nil {
		for i, c := range *p.Capabilities {
			err = errors.ValidationError(err, c.Validate(i, http.MethodPatch))
		}
	}

	return err
}

// ValidateForStatus checks the PATCH body against the experiment's current status.
// If the experiment is not in draft mode, fields that are immutable outside of draft
// are rejected as read-only.
func (p *ExperimentPatch) ValidateForStatus(status enum.ExperimentStatus) (err error) {
	if p == nil {
		return nil
	}
	err = p.Validate()

	if status != enum.ExperimentStatusDraft {
		if p.Status != nil && *p.Status != enum.ExperimentStatusUnknown {
			err = errors.ValidationError(err, validation.ReadOnly("status"))
		}
		if p.ContextType != nil && *p.ContextType != "" {
			err = errors.ValidationError(err, validation.ReadOnly("context_type"))
		}
		if len(p.InputTypes) > 0 {
			err = errors.ValidationError(err, validation.ReadOnly("input_types"))
		}
		if p.InputModality != nil && !p.InputModality.IsZero() {
			err = errors.ValidationError(err, validation.ReadOnly("input_modality"))
		}
		if p.InputSchemaID.Set {
			err = errors.ValidationError(err, validation.ReadOnly("input_schema_id"))
		}
		if len(p.OutputTypes) > 0 {
			err = errors.ValidationError(err, validation.ReadOnly("output_type"))
		}
		if p.OutputModality != nil && !p.OutputModality.IsZero() {
			err = errors.ValidationError(err, validation.ReadOnly("output_modality"))
		}
		if p.OutputSchemaID.Set {
			err = errors.ValidationError(err, validation.ReadOnly("output_schema_id"))
		}
		if p.ModelID.Set {
			err = errors.ValidationError(err, validation.ReadOnly("model_id"))
		}
		if p.ModelID.Set {
			err = errors.ValidationError(err, validation.ReadOnly("model_id"))
		}
		if p.Renderer != nil && *p.Renderer != render.Unknown {
			err = errors.ValidationError(err, validation.ReadOnly("renderer"))
		}
		if p.Prompts != nil {
			err = errors.ValidationError(err, validation.ReadOnly("prompts"))
		}
		if !p.Parameters.IsZero() {
			err = errors.ValidationError(err, validation.ReadOnly("parameters"))
		}
		if p.Capabilities != nil {
			err = errors.ValidationError(err, validation.ReadOnly("capabilities"))
		}
	}

	return err
}

func (e *Experiment) Normalize() {
	if e == nil {
		return
	}

	e.Name = strings.TrimSpace(e.Name)
	e.Slug = strings.TrimSpace(e.Slug)
	e.Description = strings.TrimSpace(e.Description)

	if e.Capabilities != nil {
		*e.Capabilities = slices.DeleteFunc(*e.Capabilities, func(c *ExperimentCapability) bool {
			return c.IsZero()
		})
	}
}

// Normalize trims the text fields and removes zero-valued capabilities. Validate calls it
// first so that validation and patching operate on the same values.
func (p *ExperimentPatch) Normalize() {
	if p == nil {
		return
	}

	if p.Name != nil {
		name := strings.TrimSpace(*p.Name)
		p.Name = &name
	}
	if p.Slug != nil {
		slug := strings.TrimSpace(*p.Slug)
		p.Slug = &slug
	}
	if p.Description != nil {
		description := strings.TrimSpace(*p.Description)
		p.Description = &description
	}
	if p.Capabilities != nil {
		*p.Capabilities = slices.DeleteFunc(*p.Capabilities, func(c *ExperimentCapability) bool {
			return c.IsZero()
		})
	}
}

//============================================================================
// Experiment Capability
//============================================================================

func (e *ExperimentCapability) Validate(index int, method string) (err *validation.FieldError) {
	if e.Type != resource.IntegrationPrompt && e.Type != resource.IntegrationResource && e.Type != resource.IntegrationTool {
		return validation.Incorrect("type", "invalid capability type").SubfieldArray("capabilities", index)
	}

	if e.ID.IsZero() {
		return validation.Missing("id").SubfieldArray("capabilities", index)
	}

	return nil
}

func (e *ExperimentCapability) IsZero() bool {
	return e == nil || (e.Type == resource.Unknown && e.ID.IsZero())
}

//============================================================================
// Format Modality and Content Type
//============================================================================

// ExperimentFormat describes one input or output group for the experiment detail view.
type ExperimentFormat struct {
	Icon        string
	Modality    string
	ContentType string
}

// InputFormats includes the experiment's context type alongside its other inputs.
func (e *Experiment) InputFormats() []ExperimentFormat {
	types := e.InputTypes
	if e.ContextType != "" && !slices.Contains(types, e.ContextType) {
		types = slices.Concat(types, []string{e.ContextType})
	}
	return experimentFormats(types, e.InputModality)
}

// OutputFormats describes the experiment's configured outputs.
func (e *Experiment) OutputFormats() []ExperimentFormat {
	return experimentFormats(e.OutputTypes, e.OutputModality)
}

func experimentFormats(types []string, configured modality.Modality) []ExperimentFormat {
	formats := make([]ExperimentFormat, 0, len(types))
	remaining := configured
	for _, contentType := range types {
		if contentType == "" {
			continue
		}

		mode, _ := modality.FromContentType(contentType)
		// Bitwise AND keeps only modalities shared by the MIME type and the experiment.
		// If none match, show the MIME type by itself.
		matched := mode & configured
		format := ExperimentFormat{
			Icon:        experimentFormatIcon(matched),
			ContentType: contentType,
		}
		if !matched.IsZero() {
			format.Modality = matched.String()
		}
		remaining &^= matched
		formats = append(formats, format)
	}

	for _, mode := range slices.Sorted(maps.Keys(remaining.Kinds())) {
		formats = append(formats, ExperimentFormat{Icon: experimentFormatIcon(mode), Modality: mode.String()})
	}
	return formats
}

// experimentFormatIcon returns a Font Awesome icon class for the given modality.
func experimentFormatIcon(m modality.Modality) string {
	switch m {
	// The switch compares the whole value. Both Text alone and Text combined
	// with Document use the text icon.
	case modality.Text, modality.Text | modality.Document:
		return "fa-align-left"
	case modality.Image:
		return "fa-image"
	case modality.Audio:
		return "fa-file-audio"
	case modality.Video:
		return "fa-file-video"
	case modality.Spatial:
		return "fa-cube"
	case modality.TimeSeries:
		return "fa-chart-line"
	case modality.Robotic:
		return "fa-robot"
	case modality.Genomic:
		return "fa-dna"
	default:
		return "fa-file"
	}
}

//============================================================================
// Experiment Form Status
//============================================================================

const (
	FormSectionModality  = "modality-setup"
	FormSectionModel     = "model-selection"
	FormSectionPrompts   = "prompts"
	FormSectionTestCases = "testcases"
	CompleteIcon         = "fas fa-fw fa-check-circle text-success"
	CompleteTooltip      = "This section is complete"
	IncompleteIcon       = "fas fa-fw fa-exclamation-triangle text-warning"
	IncompleteTooltip    = "This section is missing required fields. Please complete all required fields to continue."
)

type FormStatus struct {
	ID      string
	Icon    string
	Tooltip string
}

// sectionComplete reports whether the given form section is complete.
func (e *Experiment) sectionComplete(id string) bool {
	switch id {
	case FormSectionModality:
		return !e.InputModality.IsZero() && !e.OutputModality.IsZero() && (!e.InputModality.IsText() || e.ContextType != "") && len(e.OutputTypes) > 0
	case FormSectionModel:
		return !e.ModelID.IsZero()
	case FormSectionPrompts:
		return len(e.Prompts) == 2 && e.Prompts[0] != nil && strings.TrimSpace(e.Prompts[0].Template) != "" && e.Prompts[1] != nil && strings.TrimSpace(e.Prompts[1].Template) != ""
	case FormSectionTestCases:
		return e.Info != nil && e.Info.TestCaseCount > 0
	default:
		return false
	}
}

// ExperimentFormStatus builds the template data for a form section status icon.
func ExperimentFormStatus(id string, complete bool) FormStatus {
	if complete {
		return FormStatus{
			ID:      id,
			Icon:    CompleteIcon,
			Tooltip: CompleteTooltip,
		}
	}
	return FormStatus{
		ID:      id,
		Icon:    IncompleteIcon,
		Tooltip: IncompleteTooltip,
	}
}

func (e *Experiment) FormSectionStatus(id string) FormStatus {
	return ExperimentFormStatus(id, e.sectionComplete(id))
}

// IsButtonReady determines whether or not the Run Experiment button should be disabled.
func (e *Experiment) IsButtonReady() bool {
	return e.sectionComplete(FormSectionModality) &&
		e.sectionComplete(FormSectionModel) &&
		e.sectionComplete(FormSectionPrompts) &&
		e.sectionComplete(FormSectionTestCases)
}

// FormStatusView is the template data for a draft form section save response. It
// carries the section status icon plus the experiment ID and submit button state so
// the response can refresh the submit button out of band.
type FormStatusView struct {
	SectionStatus FormStatus
	ExperimentID  ulid.ULID
	Ready         bool
}

// FormStatusView builds the template data for saving the given form section.
func (e *Experiment) FormStatusView(section string) FormStatusView {
	return FormStatusView{
		SectionStatus: e.FormSectionStatus(section),
		ExperimentID:  e.ID,
		Ready:         e.IsButtonReady(),
	}
}
