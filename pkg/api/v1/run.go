package api

import (
	"encoding/json"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v1/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

type Run struct {
	ID        ulid.ULID   `json:"id,omitempty"`
	Status    string      `json:"status"`
	TestCases []*TestCase `json:"test_cases,omitempty"`
	Created   time.Time   `json:"created,omitempty"`
	Modified  time.Time   `json:"modified,omitempty"`
}

type RunSummary struct {
	Status           enum.TaskStatus   `json:"status"`                      // Status of the run (e.g. created, running, completed)
	InputTokens      int64             `json:"input_tokens,omitempty"`      // Number of input tokens used in the run
	OutputTokens     int64             `json:"output_tokens,omitempty"`     // Number of output tokens generated in the run
	TotalCost        float64           `json:"total_cost,omitempty"`        // Total cost of the run in USD
	EnergyCost       float64           `json:"energy_cost,omitempty"`       // Total energy cost of the run in kWh
	InferenceLatency time.Duration     `json:"inference_latency,omitempty"` // Latency of the inference process
	GenerationCounts *GenerationCounts `json:"generation_counts,omitempty"` // Counts of generations by status
}

type GenerationCounts struct {
	Total     int64 `json:"total"`
	Active    int64 `json:"active"`
	Completed int64 `json:"completed"`
	Failed    int64 `json:"failed"`
	Canceled  int64 `json:"canceled"`
}

// CreateRunRequest is the request body for creating a new run. The client should
// specify the model, model params, and prompt templates for the experiment run.
// Generally, a single experiment run will only change one of these variables, so only
// one of the fields should be of length > 1.
type CreateRunRequest struct {
	ModelIDs          []ulid.ULID      `json:"model_ids"`
	PromptTemplateIDs []ulid.ULID      `json:"prompt_template_ids"`
	ModelParameters   []map[string]any `json:"model_parameters,omitempty"`
}

type RunList struct {
	Page *paging.Page `json:"page"`
	Runs []*Run       `json:"runs"`
}

type RunListQuery struct {
	paging.PageQuery
}

func NewRun(r *models.Run) (run *Run, err error) {
	run = &Run{
		ID:       r.ID,
		Status:   r.Status.String(),
		Created:  r.Created,
		Modified: r.Modified,
	}

	return run, nil
}

func NewRunList(page *models.RunPage) (out *RunList, err error) {
	out = &RunList{
		Runs: make([]*Run, 0, len(page.Runs)),
	}

	if out.Page, err = paging.NewPage(page.Page, len(page.Runs)); err != nil {
		return nil, err
	}

	for _, r := range page.Runs {
		run := &Run{
			ID:       r.ID,
			Status:   r.Status.String(),
			Created:  r.Created,
			Modified: r.Modified,
		}
		out.Runs = append(out.Runs, run)
	}

	return out, nil
}

func (r *Run) Model() (model *models.Run, err error) {
	model = &models.Run{
		BaseModel: models.BaseModel{
			ID:       r.ID,
			Created:  r.Created,
			Modified: r.Modified,
		},
	}

	if model.Status, err = enum.ParseTaskStatus(r.Status); err != nil {
		return nil, err
	}

	return model, nil
}

// Validate a run request provided by the API.
func (r *CreateRunRequest) Validate() (err error) {
	// Check for duplicate model IDs
	modelIDs := make(map[ulid.ULID]struct{}, len(r.ModelIDs))
	for _, id := range r.ModelIDs {
		if _, ok := modelIDs[id]; ok {
			return ValidationError(err, DuplicateField("model_ids", id.String()))
		} else {
			modelIDs[id] = struct{}{}
		}
	}

	// Need at least one model ID for inference
	if len(r.ModelIDs) == 0 {
		return ValidationError(err, MissingField("model_ids"))
	}

	// Check for duplicate prompt template IDs
	promptTemplateIDs := make(map[ulid.ULID]struct{}, len(r.PromptTemplateIDs))
	for _, id := range r.PromptTemplateIDs {
		if _, ok := promptTemplateIDs[id]; ok {
			return ValidationError(err, DuplicateField("prompt_template_ids", id.String()))
		} else {
			promptTemplateIDs[id] = struct{}{}
		}
	}

	// Need at least one prompt template ID for inference
	if len(r.PromptTemplateIDs) == 0 {
		return ValidationError(err, MissingField("prompt_template_ids"))
	}

	// Ensure there is at least one model parameter
	if len(r.ModelParameters) == 0 {
		r.ModelParameters = []map[string]any{{}}
	}

	// Check for duplicate model parameters
	modelParameters := make(map[string]struct{}, len(r.ModelParameters))
	for _, params := range r.ModelParameters {
		// Ensure parameters are JSON serializable
		var v []byte
		if v, err = json.Marshal(params); err != nil {
			return ValidationError(err, IncorrectField("model_parameters", err.Error()))
		}

		paramString := string(v)
		if _, ok := modelParameters[paramString]; ok {
			return ValidationError(err, DuplicateField("model_parameters", paramString))
		} else {
			modelParameters[paramString] = struct{}{}
		}
	}

	// Only one of the fields should be of length > 1
	counts := map[string]int{
		"model_ids":           len(r.ModelIDs),
		"prompt_template_ids": len(r.PromptTemplateIDs),
		"model_parameters":    len(r.ModelParameters),
	}
	var variableField string
	for field, count := range counts {
		if count > 1 {
			if variableField != "" {
				return ValidationError(err, &FieldError{
					verb:  "only one of these fields may be of length > 1",
					field: "model_ids, prompt_template_ids, model_parameters",
				})
			} else {
				variableField = field
			}
		}
	}

	if variableField == "" {
		err = ValidationError(err, &FieldError{
			verb:  "one of these fields must be of length > 1",
			field: "model_ids, prompt_template_ids, model_parameters",
		})
	}

	return err
}

// Validate a run provided by the API.
func (r *Run) Validate() (err error) {
	if !r.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if r.Status != "" {
		err = ValidationError(err, ReadOnlyField("status"))
	}

	return err
}

func (q *RunListQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}

func (s *RunSummary) TokenCount() int64 {
	return s.InputTokens + s.OutputTokens
}
