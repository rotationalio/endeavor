package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/ulid"
)

type Experiment struct {
	ID               ulid.ULID             `json:"id,omitempty"`
	Name             string                `json:"name"`
	Status           enum.ExperimentStatus `json:"status"`
	LLMID            ulid.ULID             `json:"llm_id"`
	PromptTemplateID ulid.ULID             `json:"prompt_template_id"`
	ModelParams      map[string]any        `json:"model_params"`
	NumActive        int                   `json:"num_active"`
	NumCompleted     int                   `json:"num_completed"`
	NumFailed        int                   `json:"num_failed"`
	NumResults       int                   `json:"num_results"`
	Created          time.Time             `json:"created"`
	Modified         time.Time             `json:"modified"`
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
		ID:               e.ID,
		Name:             e.Name,
		Status:           e.Status,
		LLMID:            e.LLMID,
		PromptTemplateID: e.PromptTemplateID,
		ModelParams:      e.ModelParams,
		NumActive:        e.NumActive(),
		NumCompleted:     e.NumCompleted(),
		NumFailed:        e.NumFailed(),
		NumResults:       e.NumResults(),
		Created:          e.Created,
		Modified:         e.Modified,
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
		out.Experiments = append(out.Experiments, &Experiment{
			ID:               e.ID,
			Name:             e.Name,
			LLMID:            e.LLMID,
			PromptTemplateID: e.PromptTemplateID,
			ModelParams:      e.ModelParams,
			Status:           e.Status,
			Created:          e.Created,
			Modified:         e.Modified,
		})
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
		Name:             e.Name,
		LLMID:            e.LLMID,
		PromptTemplateID: e.PromptTemplateID,
		ModelParams:      e.ModelParams,
		Status:           e.Status,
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

	if e.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	return err
}

// Update an existing experiment using the API model. The update preserves values that
// are not exposed to the frontend, such as foreign keys.
func (e *Experiment) Update(existing *models.Experiment) (err error) {
	if e.Name == "" {
		return ValidationError(err, MissingField("name"))
	}

	if e.LLMID.IsZero() {
		return ValidationError(err, MissingField("llm_id"))
	}

	if e.PromptTemplateID.IsZero() {
		return ValidationError(err, MissingField("prompt_template_id"))
	}

	// Only editable in draft mode
	if existing.Status != enum.ExperimentStatusDraft {
		if e.LLMID.Compare(existing.LLMID) != 0 {
			return ValidationError(err, IncorrectField("llm_id", "can only change llm_id in draft status"))
		}

		if e.PromptTemplateID.Compare(existing.PromptTemplateID) != 0 {
			return ValidationError(err, IncorrectField("prompt_template_id", "can only change prompt_template_id in draft status"))
		}

		if !utils.MapsEqual(e.ModelParams, existing.ModelParams) {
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

	existing.Name = e.Name
	existing.LLMID = e.LLMID
	existing.PromptTemplateID = e.PromptTemplateID
	existing.ModelParams = e.ModelParams
	existing.Status = e.Status
	return nil
}
