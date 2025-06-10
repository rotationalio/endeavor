package api

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Model struct {
	ID            ulid.ULID `json:"id,omitempty"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Provider      string    `json:"provider"`
	NumParameters string    `json:"num_parameters"`
	VocabSize     string    `json:"vocab_size"`
	ContextSize   string    `json:"context_size"`
	Created       time.Time `json:"created,omitempty"`
	Modified      time.Time `json:"modified,omitempty"`
}

func NewModel(m *models.Model) *Model {
	return &Model{
		ID:            m.ID,
		Name:          m.Name,
		Description:   m.Description,
		Provider:      m.Provider,
		NumParameters: m.NumParameters.String,
		VocabSize:     m.VocabSize.String,
		ContextSize:   m.ContextSize.String,
		Created:       m.Created,
		Modified:      m.Modified,
	}
}

type ModelResult struct {
	ID              ulid.ULID           `json:"id,omitempty"`
	Status          string              `json:"status"`
	ModelInfo       *Model              `json:"model"`
	ModelParameters map[string]any      `json:"model_parameters,omitempty"`
	RenderedPrompt  []map[string]string `json:"rendered_prompt"`
	Output          string              `json:"output,omitempty"`
	Created         time.Time           `json:"created,omitempty"`
	Modified        time.Time           `json:"modified,omitempty"`
}

type ModelResultList struct {
	Page         *ModelResultListQuery `json:"page"`
	ModelResults []*ModelResult        `json:"model_results"`
}

type ModelResultListQuery struct {
	PageQuery
}

func (q *ModelResultListQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken == "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}

func NewModelResult(r *models.ModelResult) (out *ModelResult, err error) {
	out = &ModelResult{
		ID:              r.ID,
		Status:          r.Status.String(),
		ModelParameters: r.ModelParams,
		RenderedPrompt:  r.RenderedPrompt,
		Output:          r.Output.String,
		Created:         r.Created,
		Modified:        r.Modified,
	}

	var model *models.Model
	if model, err = r.Model(); err != nil {
		return nil, err
	}
	out.ModelInfo = NewModel(model)

	return out, nil
}

func NewModelResultList(page *models.ModelResultPage) (out *ModelResultList, err error) {
	out = &ModelResultList{
		ModelResults: make([]*ModelResult, 0, len(page.ModelResults)),
	}

	if page.PrevPage != nil {
		out.Page = &ModelResultListQuery{
			PageQuery: PageQuery{},
		}

		if out.Page.NextPageToken, err = page.PrevPage.Token(); err != nil {
			return nil, err
		}
	}

	for _, r := range page.ModelResults {
		var result *ModelResult
		if result, err = NewModelResult(r); err != nil {
			return nil, err
		}
		out.ModelResults = append(out.ModelResults, result)
	}

	return out, nil
}
