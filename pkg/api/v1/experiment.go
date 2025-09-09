package api

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/slug"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/ulid"
)

type Experiment struct {
	ID           ulid.ULID             `json:"id,omitempty"`
	Name         string                `json:"name"`
	Slug         string                `json:"slug,omitempty"`
	Status       enum.ExperimentStatus `json:"status"`
	LLMID        ulid.ULID             `json:"llm_id"`
	Prompts      Prompts               `json:"prompts,omitempty"`
	ModelParams  json.RawMessage       `json:"model_params,omitempty"`
	NumActive    int                   `json:"num_active,omitempty"`
	NumCompleted int                   `json:"num_completed,omitempty"`
	NumFailed    int                   `json:"num_failed,omitempty"`
	NumResults   int                   `json:"num_results,omitempty"`
	Created      time.Time             `json:"created"`
	Modified     time.Time             `json:"modified"`
}

type ExperimentListQuery struct {
	PageQuery
}

type ExperimentList struct {
	Page        *Page         `json:"page,omitempty"`
	Experiments []*Experiment `json:"experiments"`
}

// Convert the model to the API type
func NewExperiment(e *models.Experiment) (experiment *Experiment, err error) {
	experiment = &Experiment{
		ID:           e.ID,
		Name:         e.Name,
		Slug:         e.Slug,
		Status:       e.Status,
		LLMID:        e.LLMID,
		NumActive:    e.NumActive(),
		NumCompleted: e.NumCompleted(),
		NumFailed:    e.NumFailed(),
		NumResults:   e.NumResults(),
		Created:      e.Created,
		Modified:     e.Modified,
	}

	if experiment.ModelParams, err = json.Marshal(e.ModelParams); err != nil {
		return nil, err
	}

	if experiment.Prompts, err = NewPrompts(e.Prompts); err != nil {
		return nil, err
	}

	return experiment, nil
}

func NewExperimentList(page *models.ExperimentPage) (out *ExperimentList, err error) {
	out = &ExperimentList{
		Experiments: make([]*Experiment, 0, len(page.Experiments)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Experiments)); err != nil {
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

// Return model params as a human-readable string
func (e *Experiment) ModelParamsString() (s string) {
	if len(e.ModelParams) == 0 {
		return "None"
	}

	// Prettify the JSON or return the raw string
	var buf bytes.Buffer
	if err := json.Indent(&buf, e.ModelParams, "", "  "); err != nil {
		return string(e.ModelParams)
	}

	// Better display for empty values
	switch s = buf.String(); s {
	case "null", "{}", "[]":
		return "None"
	}
	return s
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

	if len(e.ModelParams) > 0 {
		var modelParams any
		if err = json.Unmarshal(e.ModelParams, &modelParams); err != nil {
			return nil, err
		}

		switch v := modelParams.(type) {
		case map[string]any:
			model.ModelParams = v
		case string:
			if v != "" {
				if err = json.Unmarshal([]byte(v), &model.ModelParams); err != nil {
					return nil, ValidationError(err, IncorrectField("model_params", "must be a JSON object"))
				}
			}
		default:
			return nil, ValidationError(err, IncorrectField("model_params", "must be a JSON object"))
		}
	}

	if model.Prompts, err = e.Prompts.Model(); err != nil {
		return nil, err
	}

	return model, nil
}

// Validate an experiment on creation
func (e *Experiment) ValidateCreate() (err error) {
	if !e.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if e.Status != enum.ExperimentStatusDraft && e.Status != enum.ExperimentStatusReady {
		err = ValidationError(err, IncorrectField("status", "must be draft or ready on creation"))
	}

	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	// Validate the slug if provided, otherwise it will be auto-generated
	e.Slug = strings.TrimSpace(e.Slug)
	if e.Slug != "" {
		if verr := slug.Validate(e.Slug); verr != nil {
			err = ValidationError(err, IncorrectField("slug", verr.Error()))
		}
	}

	if e.Prompts == nil {
		err = ValidationError(err, MissingField("prompts"))
	} else {
		if verr := e.Prompts.Validate(true); verr != nil {
			err = ValidationError(err, IncorrectField("prompts", verr.Error()))
		}
	}

	// Must have an LLM and a prompt template if this is ready
	if e.Status == enum.ExperimentStatusReady {
		if e.LLMID.IsZero() {
			err = ValidationError(err, MissingField("llm_id"))
		}

		if e.Prompts == nil {
			err = ValidationError(err, MissingField("prompts"))
		}
	}

	return err
}

// Update an existing experiment using the API model. The update preserves values that
// are not exposed to the frontend, such as foreign keys.
func (e *Experiment) Update(existing *models.Experiment) (err error) {
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return ValidationError(err, MissingField("name"))
	}

	e.Slug = strings.TrimSpace(e.Slug)
	if e.Slug != "" {
		if verr := slug.Validate(e.Slug); verr != nil {
			return ValidationError(err, IncorrectField("slug", verr.Error()))
		}
	}

	if e.LLMID.IsZero() {
		return ValidationError(err, MissingField("llm_id"))
	}

	if e.Prompts == nil {
		return ValidationError(err, MissingField("prompts"))
	}

	var modelParams map[string]any
	if len(e.ModelParams) > 0 {
		modelParams = make(map[string]any)
		if err = json.Unmarshal(e.ModelParams, &modelParams); err != nil {
			return ValidationError(err, IncorrectField("model_params", "cannot unmarshal model params as JSON object"))
		}
	}

	// Only editable in draft mode
	if existing.Status != enum.ExperimentStatusDraft {
		if e.LLMID.Compare(existing.LLMID) != 0 {
			return ValidationError(err, IncorrectField("llm_id", "can only change llm_id in draft status"))
		}

		if !e.Prompts.Equals(existing.Prompts) {
			return ValidationError(err, IncorrectField("prompt_template", "can only change prompt_template in draft status"))
		}

		if !utils.MapsEqual(modelParams, existing.ModelParams) {
			return ValidationError(err, IncorrectField("model_params", "can only change model_params in draft status"))
		}
	}

	// Ensure state transitions are valid
	if e.Status != existing.Status {
		switch e.Status {
		case enum.ExperimentStatusDraft:
			return ValidationError(err, IncorrectField("status", "cannot change status to draft"))
		case enum.ExperimentStatusReady:
			if existing.Status != enum.ExperimentStatusDraft {
				return ValidationError(err, IncorrectField("status", "can only transition to ready from draft"))
			}
		case enum.ExperimentStatusActive:
			return ValidationError(err, IncorrectField("status", "cannot change status to active"))
		case enum.ExperimentStatusArchived:
		default:
			return ValidationError(err, IncorrectField("status", "invalid update for status"))
		}
	}

	// Validate the prompts
	if err = e.Prompts.Validate(false); err != nil {
		return ValidationError(err, IncorrectField("prompts", "invalid prompt template"))
	}

	if existing.Prompts, err = e.Prompts.Model(); err != nil {
		return err
	}

	existing.Name = e.Name
	existing.Slug = e.Slug
	existing.LLMID = e.LLMID
	existing.ModelParams = modelParams
	existing.Status = e.Status
	return nil
}
