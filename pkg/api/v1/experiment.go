package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

type Experiment struct {
	ID                    ulid.ULID              `json:"id,omitempty"`
	Name                  string                 `json:"name"`
	Slug                  string                 `json:"slug,omitempty"`
	Status                enum.ExperimentStatus  `json:"status"`
	LLMID                 ulid.ULID              `json:"llm_id"`
	Prompts               Prompts                `json:"prompts,omitempty"`
	ModelParams           json.RawMessage        `json:"model_params,omitempty"`
	RunSummary            *RunSummary            `json:"run_summary,omitempty"`
	TestCases             int64                  `json:"test_cases,omitempty"`
	AvailableCapabilities *AvailableCapabilities `json:"available_capabilities,omitempty"`
	Created               time.Time              `json:"created"`
	Modified              time.Time              `json:"modified"`

	// Internal fields not exposed via the API
	cachedParams map[string]any
}

type AvailableCapabilities struct {
	Integration ulid.ULID   `json:"integration,omitempty"`
	Tools       []ulid.ULID `json:"tools,omitempty"`
	Resources   []ulid.ULID `json:"resources,omitempty"`
	Prompts     []ulid.ULID `json:"prompts,omitempty"`
}
type ExperimentListQuery struct {
	paging.PageQuery
}

type ExperimentList struct {
	Page        *paging.Page  `json:"page,omitempty"`
	Experiments []*Experiment `json:"experiments"`
}

// Stores slices containing the metric scores for all experiment generations
// with the metric's type name (ex: "token-count") as the key.
type ExperimentScores struct {
	Scores map[string][]float64 `json:"scores"`
}

// Convert the model to the API type
func NewExperiment(e *models.Experiment) (experiment *Experiment, err error) {
	experiment = &Experiment{
		ID:        e.ID,
		Name:      e.Name,
		Slug:      e.Slug,
		Status:    e.Status,
		LLMID:     e.LLMID,
		Created:   e.Created,
		Modified:  e.Modified,
		TestCases: e.TestCases,
	}

	if experiment.ModelParams, err = json.Marshal(e.ModelParams); err != nil {
		return nil, err
	}

	if experiment.Prompts, err = NewPrompts(e.Prompts); err != nil {
		return nil, err
	}

	if e.Status >= enum.ExperimentStatusActive {
		if run := e.CurrentRun(); run != nil {
			experiment.RunSummary = &RunSummary{
				Status:           run.Status,
				InputTokens:      run.InputTokens,
				OutputTokens:     run.OutputTokens,
				TotalCost:        run.TotalCost,
				EnergyCost:       run.EnergyCost,
				InferenceLatency: run.InferenceLatency,
				GenerationCounts: &GenerationCounts{
					Total:     run.TaskCount(),
					Active:    0, // TODO: run.ActiveGenerations is not currently being computed.
					Completed: run.Completed,
					Failed:    run.Failed,
					Canceled:  run.Canceled,
				},
			}
		}
	}

	if e.AvailableCapabilities != nil {
		experiment.AvailableCapabilities = &AvailableCapabilities{
			Integration: e.AvailableCapabilities.Integration,
			Tools:       e.AvailableCapabilities.Tools,
			Resources:   e.AvailableCapabilities.Resources,
			Prompts:     e.AvailableCapabilities.Prompts,
		}
	}

	return experiment, nil
}

func NewExperimentList(page *models.ExperimentPage) (out *ExperimentList, err error) {
	out = &ExperimentList{
		Experiments: make([]*Experiment, 0, len(page.Experiments)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Experiments)); err != nil {
		return nil, err
	}

	for _, e := range page.Experiments {
		var experiment *Experiment
		if experiment, err = NewExperiment(e); err != nil {
			return nil, err
		}
		out.Experiments = append(out.Experiments, experiment)
	}

	return out, nil
}

// Convert the API type to the database model
func (e *Experiment) Model() (model *models.Experiment, err error) {
	if e == nil {
		return nil, nil
	}

	model = &models.Experiment{
		BaseModel: models.BaseModel{
			ID:       e.ID,
			Created:  e.Created,
			Modified: e.Modified,
		},
		Name:   e.Name,
		Slug:   e.Slug,
		LLMID:  e.LLMID,
		Status: e.Status,
	}

	if model.ModelParams, err = e.modelParams(); err != nil {
		return nil, err
	}

	if model.Prompts, err = e.Prompts.Model(); err != nil {
		return nil, err
	}

	if e.AvailableCapabilities != nil {
		model.AvailableCapabilities = &models.ExperimentCapabilities{
			Integration: e.AvailableCapabilities.Integration,
			Tools:       e.AvailableCapabilities.Tools,
			Resources:   e.AvailableCapabilities.Resources,
			Prompts:     e.AvailableCapabilities.Prompts,
		}
	}

	return model, nil
}

// Validate an experiment given the specified mode (POST assumes create, PUT assumes
// a full update and PATCH assumes a partial update).
func (e *Experiment) Validate(method string) (err error) {
	if !e.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if !e.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}

	if !e.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}

	e.Name = strings.TrimSpace(e.Name)
	e.Slug = strings.TrimSpace(e.Slug)

	switch method {
	case http.MethodPost, http.MethodPut:
		if errs := e.validateFields(); errs != nil {
			err = ValidationError(err, errs...)
		}
	case http.MethodPatch:
		if errs := e.validatePatch(); errs != nil {
			err = ValidationError(err, errs...)
		}
	}

	return err
}

func (e *Experiment) validateFields() (err ValidationErrors) {
	if (e.Status < enum.ExperimentStatusDraft || e.Status > enum.ExperimentStatusReady) && e.Status != enum.ExperimentStatusArchived {
		err = append(err, IncorrectField("status", "status can only be set to draft, ready, or archived by user"))
	}

	if e.Name == "" {
		err = append(err, MissingField("name"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	if e.Slug != "" {
		if verr := slugify.Validate(e.Slug); verr != nil {
			err = append(err, IncorrectField("slug", verr.Error()))
		}
	}

	if e.Prompts != nil {
		if verr := e.Prompts.Validate(true); verr != nil {
			err = append(err, IncorrectField("prompts", verr.Error()))
		}
	}

	if _, ferr := e.modelParams(); ferr != nil {
		err = append(err, ferr.(*FieldError))
	}

	// Must have an LLM and a prompt template if this is ready
	if e.Status >= enum.ExperimentStatusReady {
		if len(e.Prompts) == 0 {
			err = append(err, MissingField("prompts"))
		}

		if e.LLMID.IsZero() {
			err = append(err, MissingField("llm_id"))
		}
	}

	return err
}

func (e *Experiment) validatePatch() (err ValidationErrors) {
	if e.Status != enum.ExperimentStatusUnknown && e.Status != enum.ExperimentStatusArchived {
		if e.Status < enum.ExperimentStatusDraft || e.Status > enum.ExperimentStatusReady {
			err = append(err, IncorrectField("status", "status can only be set to draft, ready, or archived by user"))
		}
	}

	if e.Slug != "" {
		if verr := slugify.Validate(e.Slug); verr != nil {
			err = append(err, IncorrectField("slug", verr.Error()))
		}
	}

	if e.Prompts != nil {
		if verr := e.Prompts.Validate(true); verr != nil {
			err = append(err, IncorrectField("prompts", verr.Error()))
		}
	}

	if _, ferr := e.modelParams(); ferr != nil {
		err = append(err, ferr.(*FieldError))
	}
	return err
}

// Update an existing experiment using the API model. The update preserves values that
// are not exposed to the frontend, such as foreign keys.
func (e *Experiment) Update(existing *models.Experiment) (err error) {
	// Parse the model params if provided
	var modelParams map[string]any
	if modelParams, err = e.modelParams(); err != nil {
		return err
	}

	// Check fields that are only editable in certain draft mode remain unchanged.
	// NOTE: it is possible to go back to draft mode when an experiment has been run.
	if existing.Status != enum.ExperimentStatusDraft {
		if !e.LLMID.IsZero() && e.LLMID.Compare(existing.LLMID) != 0 {
			err = ValidationError(err, IncorrectField("llm_id", "can only change llm_id in draft status"))
		}

		if e.Prompts != nil && !e.Prompts.Equals(existing.Prompts) {
			err = ValidationError(err, IncorrectField("prompt_template", "can only change prompt_template in draft status"))
		}

		if modelParams != nil && !utils.MapsEqual(modelParams, existing.ModelParams) {
			err = ValidationError(err, IncorrectField("model_params", "can only change model_params in draft status"))
		}

		if e.AvailableCapabilities.IntegrationChanged(existing.AvailableCapabilities) {
			err = ValidationError(err, IncorrectField("available_capabilities", "can only change available_capabilities in draft status"))
		}
	}

	// If any of the update-specific validation fails, return an error.
	if err != nil {
		return err
	}

	// Update all fields provided in the API model
	existing.Name = e.Name
	existing.Slug = e.Slug
	existing.LLMID = e.LLMID
	existing.ModelParams = modelParams
	existing.Status = e.Status
	if e.AvailableCapabilities != nil {
		if existing.AvailableCapabilities == nil {
			existing.AvailableCapabilities = &models.ExperimentCapabilities{
				Integration: e.AvailableCapabilities.Integration,
				Tools:       e.AvailableCapabilities.Tools,
				Resources:   e.AvailableCapabilities.Resources,
				Prompts:     e.AvailableCapabilities.Prompts,
			}
		} else {
			existing.AvailableCapabilities.Integration = e.AvailableCapabilities.Integration
			existing.AvailableCapabilities.Tools = e.AvailableCapabilities.Tools
			existing.AvailableCapabilities.Resources = e.AvailableCapabilities.Resources
			existing.AvailableCapabilities.Prompts = e.AvailableCapabilities.Prompts
		}
	} else {
		// Clear Available Capabilities if an integration is not provided on update.
		existing.AvailableCapabilities = nil
	}

	if existing.Prompts, err = e.Prompts.Model(); err != nil {
		return err
	}
	return nil
}

// Patch updates an existing experiment using only the fields provided in the API model.
// Any zero-valued fields in the API struct are ignored.
func (e *Experiment) Patch(existing *models.Experiment) (err error) {
	// Check fields that are only editable in certain draft mode remain unchanged.
	if existing.Status != enum.ExperimentStatusDraft {
		if !e.LLMID.IsZero() {
			err = ValidationError(err, IncorrectField("llm_id", "can only change llm_id in draft status"))
		}

		if e.Prompts != nil {
			err = ValidationError(err, IncorrectField("prompt", "can only change prompt in draft status"))
		}

		if len(e.ModelParams) > 0 {
			err = ValidationError(err, IncorrectField("model_params", "can only change model_params in draft status"))
		}

		if e.AvailableCapabilities.IntegrationChanged(existing.AvailableCapabilities) {
			err = ValidationError(err, IncorrectField("available_capabilities", "can only change available_capabilities in draft status"))
		}
	}

	// If any of the update-specific validation fails, return an error.
	if err != nil {
		return err
	}

	// Update fields only if they are non-zero in the API data
	if e.Name != "" {
		existing.Name = e.Name
	}

	if e.Slug != "" {
		existing.Slug = e.Slug
	}

	if !e.LLMID.IsZero() {
		existing.LLMID = e.LLMID
	}

	// Parse the model params if provided
	if len(e.ModelParams) > 0 {
		if existing.ModelParams, err = e.modelParams(); err != nil {
			return err
		}
	}

	if e.Status != enum.ExperimentStatusUnknown {
		existing.Status = e.Status
	}

	if e.Prompts != nil {
		if existing.Prompts, err = e.Prompts.Model(); err != nil {
			return err
		}
	}

	if e.AvailableCapabilities.HasIntegration() {
		existing.AvailableCapabilities = &models.ExperimentCapabilities{
			Integration: e.AvailableCapabilities.Integration,
			Tools:       e.AvailableCapabilities.Tools,
			Resources:   e.AvailableCapabilities.Resources,
			Prompts:     e.AvailableCapabilities.Prompts,
		}
	}

	return nil
}

func (e *Experiment) modelParams() (map[string]any, error) {
	if e.cachedParams == nil {
		if len(e.ModelParams) > 0 {
			var msg any
			if err := json.Unmarshal(e.ModelParams, &msg); err != nil {
				return nil, IncorrectField("model_params", "model params must be valid JSON data")
			}

			switch v := msg.(type) {
			case map[string]any:
				e.cachedParams = v
			case string:
				if v != "" {
					if err := json.Unmarshal([]byte(v), &e.cachedParams); err != nil {
						return nil, IncorrectField("model_params", "must be a JSON object")
					}
				}
			default:
				return nil, IncorrectField("model_params", "must be a JSON object")
			}
		}
	}
	return e.cachedParams, nil
}

//===========================================================================
// Helper Methods
//===========================================================================

// Determine if an integration exists on an experiment.
func (c *AvailableCapabilities) HasIntegration() bool {
	return c != nil && !c.Integration.IsZero()
}

// Check if an integration has changed.
func (c *AvailableCapabilities) IntegrationChanged(existing *models.ExperimentCapabilities) bool {
	if c == nil {
		return false
	}
	if existing == nil {
		return c.HasIntegration()
	}
	return c.Integration != existing.Integration
}
