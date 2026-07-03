package api

// Generation API types and conversions for storev2 generations.

import (
	"encoding/json"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation
//=============================================================================

// Generation is the API representation of a storev2 generation.
type Generation struct {
	ID             ulid.ULID         `json:"id,omitzero"`
	TaskVersionID  ulid.ULID         `json:"task_version_id,omitzero"`
	ExperimentID   ulid.ULID         `json:"experiment_id,omitzero"`
	Title          string            `json:"title,omitzero"`
	Error          string            `json:"error,omitzero"`
	Context        json.RawMessage   `json:"context,omitempty"`
	Prompt         string            `json:"prompt,omitzero"`
	InputModality  modality.Modality `json:"input_modality,omitzero"`
	OutputModality modality.Modality `json:"output_modality,omitzero"`
	OutputText     string            `json:"output_text,omitzero"`
	Started        time.Time         `json:"started,omitzero"`
	Latency        *int64            `json:"latency,omitempty"`
	InputTokens    *int64            `json:"input_tokens,omitempty"`
	OutputTokens   *int64            `json:"output_tokens,omitempty"`
	TotalTokens    *int64            `json:"total_tokens,omitempty"`
	TokenUsage     json.RawMessage   `json:"token_usage,omitempty"`
	APICost        *float64          `json:"api_cost,omitempty"`
	EnergyCost     *float64          `json:"energy_cost,omitempty"`
	EnergyUsage    json.RawMessage   `json:"energy_usage,omitempty"`
	Created        time.Time         `json:"created,omitzero"`
	Modified       time.Time         `json:"modified,omitzero"`
}

// GenerationList is the paginated list response for generations.
type GenerationList struct {
	Page          *paging.Page  `json:"page"`
	ExperimentID  string        `json:"experiment_id,omitzero"`
	TaskVersionID string        `json:"task_version_id,omitzero"`
	Generations   []*Generation `json:"generations"`
}

// GenerationListQuery binds list query parameters for generations. Only one of
// experiment_id or task_version_id may be provided.
type GenerationListQuery struct {
	paging.PageQuery
	ExperimentID  string `json:"experiment_id,omitzero" form:"experiment_id"`
	TaskVersionID string `json:"task_version_id,omitzero" form:"task_version_id"`
}

// NewGeneration converts a store generation into an API generation.
func NewGeneration(g *models.Generation) *Generation {
	if g == nil {
		return nil
	}

	out := &Generation{
		ID:             g.ID,
		TaskVersionID:  ulidValue(g.TaskVersionID),
		ExperimentID:   ulidValue(g.ExperimentID),
		Title:          stringValue(g.Title),
		Error:          stringValue(g.Error),
		Context:        jsonValue(g.Context),
		Prompt:         stringValue(g.Prompt),
		InputModality:  modalityValue(g.InputModality),
		OutputModality: modalityValue(g.OutputModality),
		OutputText:     stringValue(g.OutputText),
		Started:        g.Started.Time(),
		Latency:        int64Ptr(g.Latency),
		InputTokens:    int64Ptr(g.InputTokens),
		OutputTokens:   int64Ptr(g.OutputTokens),
		TotalTokens:    int64Ptr(g.TotalTokens),
		TokenUsage:     jsonValue(g.TokenUsage),
		APICost:        float64Ptr(g.APICost),
		EnergyCost:     float64Ptr(g.EnergyCost),
		EnergyUsage:    jsonValue(g.EnergyUsage),
		Created:        g.Created.Time(),
		Modified:       g.Modified.Time(),
	}

	return out
}

// NewGenerationList builds a paginated generation list response.
func NewGenerationList(generations []*models.Generation, query *GenerationListQuery) *GenerationList {
	out := &GenerationList{
		Page:          paging.NewPage(&query.PageQuery),
		ExperimentID:  query.ExperimentID,
		TaskVersionID: query.TaskVersionID,
		Generations:   make([]*Generation, 0, len(generations)),
	}

	for _, g := range generations {
		if g == nil {
			continue
		}
		out.Generations = append(out.Generations, NewGeneration(g))
	}

	return out
}

// Model converts the API generation into a store generation.
func (g *Generation) Model() (*models.Generation, error) {
	if g == nil {
		return nil, nil
	}

	out := &models.Generation{
		BaseModel:      tidal.BaseModel{ID: g.ID, Created: fields.Time(g.Created), Modified: fields.Time(g.Modified)},
		TaskVersionID:  nullULID(g.TaskVersionID),
		ExperimentID:   nullULID(g.ExperimentID),
		Title:          nullString(g.Title),
		Error:          nullString(g.Error),
		Context:        nullJSON(g.Context),
		Prompt:         nullString(g.Prompt),
		InputModality:  g.InputModality.NullModality(),
		OutputModality: g.OutputModality.NullModality(),
		OutputText:     nullString(g.OutputText),
		Started:        fields.Time(g.Started),
		Latency:        nullInt64FromPtr(g.Latency),
		InputTokens:    nullInt64FromPtr(g.InputTokens),
		OutputTokens:   nullInt64FromPtr(g.OutputTokens),
		TotalTokens:    nullInt64FromPtr(g.TotalTokens),
		TokenUsage:     nullJSON(g.TokenUsage),
		APICost:        nullFloat64FromPtr(g.APICost),
		EnergyCost:     nullFloat64FromPtr(g.EnergyCost),
		EnergyUsage:    nullJSON(g.EnergyUsage),
	}

	return out, nil
}

// Validate checks generation payload constraints for create or update requests.
func (g *Generation) Validate(create bool) (err error) {
	if create && !g.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if !create && g.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}
	if !g.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !g.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}

	hasTaskVersion := !g.TaskVersionID.IsZero()
	hasExperiment := !g.ExperimentID.IsZero()
	if create {
		if hasTaskVersion == hasExperiment {
			err = errors.ValidationError(err, errors.IncorrectField("task_version_id", "exactly one of task_version_id or experiment_id is required"))
		}
	} else {
		if hasTaskVersion {
			err = errors.ValidationError(err, errors.ReadOnlyField("task_version_id"))
		}
		if hasExperiment {
			err = errors.ValidationError(err, errors.ReadOnlyField("experiment_id"))
		}
	}

	return err
}

//=============================================================================
// Generation Media
//=============================================================================

// TODO: generation media API models are intentionally deferred.
// We need the v2 media API merged first, then generation media should follow the
// same parent-relation helper pattern used by provider/models.
