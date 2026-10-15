package api

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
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
	InputSchema    *Schema               `json:"input_schema,omitzero,omitempty"`
	OutputModality modality.Modality     `json:"output_modality"`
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
	InputSchema    *Schema                 `json:"input_schema,omitempty"`
	OutputModality *modality.Modality      `json:"output_modality,omitempty"`
	OutputSchema   *Schema                 `json:"output_schema,omitempty"`
	ModelID        *string                 `json:"model_id,omitempty"`
	ModelName      *string                 `json:"model_name,omitempty"`
	Renderer       *render.Type            `json:"renderer,omitempty"`
	Prompts        []*Prompt               `json:"prompts,omitempty"`
	Parameters     NestedJSON              `json:"parameters,omitempty"`
	Info           *ExperimentInfo         `json:"info,omitempty"`
	Capabilities   *ExperimentCapabilities `json:"capabilities,omitempty"`
}

type ExperimentList struct {
	Page        *paging.Page  `json:"page"`
	Experiments []*Experiment `json:"experiments"`
}

type ExperimentListQuery struct {
	paging.PageQuery

	AgentIDs []ulid.ULID             `form:"agent_ids,parser=encoding.TextUnmarshaler"`
	TaskIDs  []ulid.ULID             `form:"task_ids,parser=encoding.TextUnmarshaler"`
	Statuses []enum.ExperimentStatus `form:"status,parser=encoding.TextUnmarshaler"`

	CreatedAfter   time.Time `form:"created_after"`
	CreatedBefore  time.Time `form:"created_before"`
	ModifiedAfter  time.Time `form:"modified_after"`
	ModifiedBefore time.Time `form:"modified_before"`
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
		OutputTypes:    stringArrayValue(e.OutputTypes),
		OutputModality: e.OutputModality,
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
		ModelID:        nullULID(e.ModelID),
		Renderer:       e.Renderer,
		Parameters:     nullJSON(e.Parameters),
		Capabilities:   e.Capabilities.Model(),
	}

	// Ensure prompts are serialized as Horizon types for the Horizon runner.
	out.Prompts, _ = MarshalHorizon(e.Prompts, e.Renderer)

	// TODO: handle other associations as needed; see the models.Experiment TODOs
	return out, nil
}

// Instead of creating a new experiment model, patch the existing experiment model with
// the data from the request body unless it is zero valued then ignore it.
//
// TODO: move this to the database layer for better SQL performance.
// It is currently here because that would require an update to tidal.
func (e *Experiment) Patch(experiment *models.Experiment) (err error) {
	if e.Name != "" {
		experiment.Name = e.Name
	}
	if e.Slug != "" {
		experiment.Slug = e.Slug
	}
	if e.Description != "" {
		experiment.Description = nullString(e.Description)
	}

	// Handle other fields only if the status is still draft mode.
	if experiment.Status == enum.ExperimentStatusDraft {
		// Can only set the status to ready if it is currently in draft mode.
		if e.Status != enum.ExperimentStatusUnknown {
			experiment.Status = e.Status
		}

		// Set context type if the input modality is text.
		if e.ContextType != "" {
			experiment.ContextType = nullString(e.ContextType)
		} else if !e.InputModality.IsZero() && !e.InputModality.IsText() {
			experiment.ContextType = nullString("")
		}
		if len(e.InputTypes) > 0 {
			experiment.InputTypes = nullStringArray(e.InputTypes)
		}
		if !e.InputModality.IsZero() {
			experiment.InputModality = e.InputModality
		}
		if len(e.OutputTypes) > 0 {
			experiment.OutputTypes = nullStringArray(e.OutputTypes)
		}
		if !e.OutputModality.IsZero() {
			experiment.OutputModality = e.OutputModality
		}
		if !e.ModelID.IsZero() {
			experiment.ModelID = nullULID(e.ModelID)
		}
		if e.Renderer != render.Unknown {
			experiment.Renderer = e.Renderer
		}
		if len(e.Prompts) > 0 {
			experiment.Prompts, _ = MarshalHorizon(e.Prompts, e.Renderer)
		}

		// Note: An empty parameters object clears parameters from the experiment which
		// is inconsistent with the PATCH behavior of the other fields.
		experiment.Parameters = nullJSON(e.Parameters)
	}

	if e.Capabilities != nil {
		experiment.Capabilities = e.Capabilities.Model()
	}

	return nil
}

// Patch applies the PATCH body to the existing experiment model. Fields that are nil
// in the body are left unchanged. Configuration fields are only changed while the
// experiment is still in draft mode.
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
		if p.OutputTypes != nil {
			experiment.OutputTypes = nullStringArray(p.OutputTypes)
		}
		if p.OutputModality != nil {
			experiment.OutputModality = *p.OutputModality
		}
		if p.ModelID != nil {
			// A blank model ID clears the model.
			if *p.ModelID == "" {
				experiment.ModelID = ulid.NullULID{}
			} else {
				var modelID ulid.ULID
				if err = modelID.UnmarshalText([]byte(*p.ModelID)); err != nil {
					return err
				}
				experiment.ModelID = nullULID(modelID)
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
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	if e.Slug != "" {
		if verr := slugify.Validate(e.Slug); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", verr.Error()))
		}
	}

	// The only status that can be set is "ready" - indicating that the experiment is
	// ready to be run. All other statuses are read-only.
	if e.Status != enum.ExperimentStatusUnknown && e.Status != enum.ExperimentStatusReady {
		err = errors.ValidationError(err, errors.IncorrectField("status", "users may only set the status to 'ready'"))
	}

	// Handle required fields on PUT requests only.
	if method == http.MethodPut {
		if e.InputModality.IsZero() {
			err = errors.ValidationError(err, errors.MissingField("input_modality"))
		}
		if e.InputModality.IsText() {
			if e.ContextType == "" {
				err = errors.ValidationError(err, errors.MissingField("context_type"))
			}

			if len(e.InputTypes) == 0 {
				err = errors.ValidationError(err, errors.MissingField("input_types"))
			}
		}
		if len(e.OutputTypes) == 0 {
			err = errors.ValidationError(err, errors.MissingField("output_types"))
		}
		if e.OutputModality.IsZero() {
			err = errors.ValidationError(err, errors.MissingField("output_modality"))
		}
		if e.Renderer == render.Unknown {
			err = errors.ValidationError(err, errors.MissingField("renderer"))
		}
		if len(e.Prompts) == 0 {
			err = errors.ValidationError(err, errors.MissingField("prompts"))
		}
	}

	// Usage should be a read-only field.
	if e.Usage != nil {
		err = errors.ValidationError(err, errors.ReadOnlyField("usage"))
	}
	// All capabilities must be valid.
	if e.Capabilities != nil {
		for i, c := range *e.Capabilities {
			err = errors.ValidationError(err, c.Validate(i, method))
		}
	}

	return err
}

// Validate checks only the fields present in the PATCH body.
func (p *ExperimentPatch) Validate() (err error) {
	if p == nil {
		return nil
	}

	// Only fields that Patch applies are considered; Info, ModelName, and the
	// schemas are not patched and therefore do not count as provided fields.
	if p.Name == nil && p.Slug == nil && p.Description == nil && p.Status == nil &&
		p.ContextType == nil && p.InputTypes == nil && p.InputModality == nil &&
		p.OutputTypes == nil && p.OutputModality == nil && p.ModelID == nil &&
		p.Renderer == nil && p.Prompts == nil && p.Parameters.IsZero() && p.Capabilities == nil {
		err = errors.ValidationError(err, errors.MissingField("experiment"))
	}

	if p.Name != nil && strings.TrimSpace(*p.Name) == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if p.Slug != nil {
		if slug := strings.TrimSpace(*p.Slug); slug == "" {
			err = errors.ValidationError(err, errors.MissingField("slug"))
		} else if serr := slugify.Validate(slug); serr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", serr.Error()))
		}
	}

	// A model ID is either blank (to clear the model) or a valid ULID.
	if p.ModelID != nil && *p.ModelID != "" {
		var modelID ulid.ULID
		if uerr := modelID.UnmarshalText([]byte(*p.ModelID)); uerr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("model_id", uerr.Error()))
		}
	}

	// The only status that can be set is "ready" - all other statuses are read-only.
	if p.Status != nil && *p.Status != enum.ExperimentStatusUnknown && *p.Status != enum.ExperimentStatusReady {
		err = errors.ValidationError(err, errors.IncorrectField("status", "users may only set the status to 'ready'"))
	}

	// All capabilities must be valid.
	if p.Capabilities != nil {
		for i, c := range *p.Capabilities {
			err = errors.ValidationError(err, c.Validate(i, http.MethodPatch))
		}
	}

	return err
}

// If the status is not draft mode and the method is PATCH, then additional validation
// occurs for read only fields that are immutable.
func (e *Experiment) ValidateForStatus(method string, status enum.ExperimentStatus) (err error) {
	e.Normalize()
	err = e.Validate(method)

	if method == http.MethodPatch && status != enum.ExperimentStatusDraft {
		if e.Status != enum.ExperimentStatusUnknown {
			err = errors.ReadOnlyField("status")
		}
		if e.ContextType != "" {
			err = errors.ReadOnlyField("context_type")
		}
		if len(e.InputTypes) > 0 {
			err = errors.ReadOnlyField("input_types")
		}
		if !e.InputModality.IsZero() {
			err = errors.ReadOnlyField("input_modality")
		}
		if len(e.OutputTypes) > 0 {
			err = errors.ReadOnlyField("output_type")
		}
		if !e.OutputModality.IsZero() {
			err = errors.ReadOnlyField("output_modality")
		}
		if e.Renderer != render.Unknown {
			err = errors.ReadOnlyField("renderer")
		}
		if len(e.Prompts) > 0 {
			err = errors.ReadOnlyField("prompts")
		}
		if !e.Parameters.IsZero() {
			err = errors.ReadOnlyField("parameters")
		}
		if e.Capabilities != nil {
			err = errors.ReadOnlyField("capabilities")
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
			err = errors.ReadOnlyField("status")
		}
		if p.ContextType != nil && *p.ContextType != "" {
			err = errors.ReadOnlyField("context_type")
		}
		if len(p.InputTypes) > 0 {
			err = errors.ReadOnlyField("input_types")
		}
		if p.InputModality != nil && !p.InputModality.IsZero() {
			err = errors.ReadOnlyField("input_modality")
		}
		if len(p.OutputTypes) > 0 {
			err = errors.ReadOnlyField("output_type")
		}
		if p.OutputModality != nil && !p.OutputModality.IsZero() {
			err = errors.ReadOnlyField("output_modality")
		}
		if p.Renderer != nil && *p.Renderer != render.Unknown {
			err = errors.ReadOnlyField("renderer")
		}
		if p.Prompts != nil {
			err = errors.ReadOnlyField("prompts")
		}
		if !p.Parameters.IsZero() {
			err = errors.ReadOnlyField("parameters")
		}
		if p.Capabilities != nil {
			err = errors.ReadOnlyField("capabilities")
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

//============================================================================
// Experiment Capability
//============================================================================

func (e *ExperimentCapability) Validate(index int, method string) (err *errors.FieldError) {
	if e.Type != resource.IntegrationPrompt && e.Type != resource.IntegrationResource && e.Type != resource.IntegrationTool {
		return errors.IncorrectField("type", "invalid capability type").SubfieldArray("capabilities", index)
	}

	if e.ID.IsZero() {
		return errors.MissingField("id").SubfieldArray("capabilities", index)
	}

	return nil
}

func (e *ExperimentCapability) IsZero() bool {
	return e == nil || (e.Type == resource.Unknown && e.ID.IsZero())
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
