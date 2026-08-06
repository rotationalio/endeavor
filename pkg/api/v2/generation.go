package api

// Generation API types and conversions for storev2 generations.

import (
	"encoding/json"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation
//=============================================================================

// Generation is the API representation of a storev2 generation.
type Generation struct {
	DTO
	TaskVersionID  ulid.ULID         `json:"task_version_id,omitzero"`
	ExperimentID   ulid.ULID         `json:"experiment_id,omitzero"`
	Title          string            `json:"title,omitzero"`
	Error          string            `json:"error,omitzero"`
	Context        NestedJSON        `json:"context,omitempty"`
	Prompt         []*Prompt         `json:"prompt,omitzero"`
	InputModality  modality.Modality `json:"input_modality,omitzero"`
	OutputModality modality.Modality `json:"output_modality,omitzero"`
	OutputText     string            `json:"output_text,omitzero"`
	Started        time.Time         `json:"started,omitzero"`
	Latency        *int64            `json:"latency,omitempty"`
	InputTokens    *int64            `json:"input_tokens,omitempty"`
	OutputTokens   *int64            `json:"output_tokens,omitempty"`
	TotalTokens    *int64            `json:"total_tokens,omitempty"`
	TokenUsage     NestedJSON        `json:"token_usage,omitempty"`
	APICost        *float64          `json:"api_cost,omitempty"`
	EnergyCost     *float64          `json:"energy_cost,omitempty"`
	EnergyUsage    NestedJSON        `json:"energy_usage,omitempty"`
}

// GenerationList is the paginated list response for generations.
type GenerationList struct {
	Page          *paging.Page  `json:"page"`
	ExperimentID  ulid.ULID     `json:"experiment_id,omitzero"`
	TaskVersionID ulid.ULID     `json:"task_version_id,omitzero"`
	Generations   []*Generation `json:"generations"`
}

// GenerationListQuery binds list query parameters for generations. Only one of
// experiment_id or task_version_id may be provided.
type GenerationListQuery struct {
	paging.PageQuery
	ExperimentID  ulid.ULID `json:"experiment_id,omitzero" form:"experiment_id,parser=encoding.TextUnmarshaler"`
	TaskVersionID ulid.ULID `json:"task_version_id,omitzero" form:"task_version_id,parser=encoding.TextUnmarshaler"`
}

// NewGeneration converts a store generation into an API generation.
func NewGeneration(g *models.Generation) *Generation {
	if g == nil {
		return nil
	}

	out := &Generation{
		DTO:            DTO{ID: g.ID, Created: g.Created.Time(), Modified: g.Modified.Time()},
		TaskVersionID:  ulidValue(g.TaskVersionID),
		ExperimentID:   ulidValue(g.ExperimentID),
		Title:          stringValue(g.Title),
		Error:          stringValue(g.Error),
		Context:        jsonValue(g.Context),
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
	}

	if g.Prompt.Valid {
		var prompts []*horizon.Message
		if err := json.Unmarshal(g.Prompt.JSONB, &prompts); err != nil {
			return out
		}

		// TODO: the rendered prompt is returned as "template" not "content".
		out.Prompt = make([]*Prompt, len(prompts))
		for i, p := range prompts {
			out.Prompt[i] = &Prompt{
				Index:    uint(i),
				Role:     p.Role,
				Template: p.Content,
			}
		}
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

func (q *GenerationListQuery) Validate() (err error) {
	err = q.PageQuery.Validate()

	if !q.ExperimentID.IsZero() && !q.TaskVersionID.IsZero() {
		err = errors.ValidationError(err, errors.OneOfTooMany("experiment_id", "task_version_id"))
	}

	return err
}

func (q *GenerationListQuery) Filter(order string) (filter *filter.Filter) {
	filter = q.PageQuery.Filter(order)
	switch {
	case !q.ExperimentID.IsZero():
		filter = filter.Where("experiment_id", tidal.Eq, q.ExperimentID)
	case !q.TaskVersionID.IsZero():
		filter = filter.Where("task_version_id", tidal.Eq, q.TaskVersionID)
	}

	return filter
}

//=============================================================================
// Generation Media
//=============================================================================

// TODO: generation media API models are intentionally deferred.
// We need the v2 media API merged first, then generation media should follow the
// same parent-relation helper pattern used by provider/models.
