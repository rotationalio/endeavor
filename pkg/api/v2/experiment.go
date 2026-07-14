package api

import (
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

type Experiment struct {
	DTO
	Name           string                `json:"name"`
	Slug           string                `json:"slug"`
	Status         enum.ExperimentStatus `json:"status"`
	InputType      string                `json:"input_type"`
	InputModality  modality.Modality     `json:"input_modality"`
	OutputType     string                `json:"output_type"`
	InputSchema    *Schema               `json:"input_schema,omitzero,omitempty"`
	OutputModality modality.Modality     `json:"output_modality"`
	OutputSchema   *Schema               `json:"output_schema,omitzero,omitempty"`
	Renderer       render.Type           `json:"renderer"`
	Prompts        json.RawMessage       `json:"prompts"`
	Parameters     json.RawMessage       `json:"parameters"`
	Usage          *Usage                `json:"usage,omitempty"`
}

type ExperimentList struct {
	Page        *paging.Page  `json:"page"`
	Experiments []*Experiment `json:"experiments"`
}

type ExperimentListQuery struct {
	paging.PageQuery
}

func NewExperiment(e *models.Experiment) *Experiment {
	return &Experiment{
		DTO: DTO{ID: e.ID, Created: e.Created.Time(), Modified: e.Modified.Time()},
	}
}

func NewExperimentList(experiments []*models.Experiment, query *paging.PageQuery) *ExperimentList {
	return nil
}

func (e *Experiment) URL(deleted bool) string {
	return ""
}

func (e *Experiment) Model() (out *models.Experiment, err error) {
	return nil, nil
}

func (e *Experiment) Validate(create bool) (err error) {
	e.Normalize()
	err = e.DTO.Validate(create)

	return err
}

func (e *Experiment) Normalize() {
	return
}
