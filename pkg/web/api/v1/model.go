package api

import (
	"net/url"
	"time"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Model struct {
	ID            ulid.ULID `json:"id,omitempty"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Provider      string    `json:"provider"`
	Endpoint      string    `json:"endpoint,omitempty"`
	NumParameters string    `json:"num_parameters,omitempty"`
	VocabSize     string    `json:"vocab_size,omitempty"`
	ContextSize   string    `json:"context_size,omitempty"`
	Created       time.Time `json:"created,omitempty"`
	Modified      time.Time `json:"modified,omitempty"`
}

type ModelList struct {
	Page   *Page    `json:"page"`
	Models []*Model `json:"models"`
}

type ModelListQuery struct {
	PageQuery
}

func NewModel(m *models.Model) *Model {
	return &Model{
		ID:            m.ID,
		Name:          m.Name,
		Description:   m.Description,
		Provider:      m.Provider,
		Endpoint:      m.Endpoint.String,
		NumParameters: m.NumParameters.String,
		VocabSize:     m.VocabSize.String,
		ContextSize:   m.ContextSize.String,
		Created:       m.Created,
		Modified:      m.Modified,
	}
}

func NewModelList(page *models.ModelPage) (out *ModelList, err error) {
	out = &ModelList{
		Models: make([]*Model, 0, len(page.Models)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Models)); err != nil {
		return nil, err
	}

	for _, m := range page.Models {
		out.Models = append(out.Models, NewModel(m))
	}

	return out, nil
}

// Convert the API type to the database model
func (m *Model) Model() *models.Model {
	return &models.Model{
		BaseModel: models.BaseModel{
			ID:       m.ID,
			Created:  m.Created,
			Modified: m.Modified,
		},
		Name:          m.Name,
		Description:   m.Description,
		Provider:      m.Provider,
		Endpoint:      models.NullString(m.Endpoint),
		NumParameters: models.NullString(m.NumParameters),
		VocabSize:     models.NullString(m.VocabSize),
		ContextSize:   models.NullString(m.ContextSize),
	}
}

// Validate a model
func (m *Model) Validate(create bool) (err error) {
	if create && !m.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if m.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	if m.Description == "" {
		err = ValidationError(err, MissingField("description"))
	}

	if m.Provider == "" {
		err = ValidationError(err, MissingField("provider"))
	}

	// Should be able to parse endpoint if provided
	if m.Endpoint != "" {
		// TODO: This is a pretty permissive check, what endpoint formats are valid?
		if _, verr := url.Parse(m.Endpoint); verr != nil {
			err = ValidationError(err, IncorrectField("endpoint", verr.Error()))
		}
	}

	return err
}

type ModelResult struct {
	ID              ulid.ULID      `json:"id,omitempty"`
	Status          string         `json:"status"`
	ModelInfo       *Model         `json:"model,omitempty"`
	ModelParameters map[string]any `json:"model_parameters,omitempty"`
	RenderedPrompt  []ChatMessage  `json:"rendered_prompt"`
	Output          string         `json:"output,omitempty"`
	Created         time.Time      `json:"created,omitempty"`
	Modified        time.Time      `json:"modified,omitempty"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ModelResultList struct {
	Page         *Page          `json:"page"`
	ModelResults []*ModelResult `json:"model_results"`
}

type ModelResultListQuery struct {
	PageQuery
}

func NewModelResult(r *models.ModelResult) (out *ModelResult, err error) {
	out = &ModelResult{
		ID:              r.ID,
		Status:          r.Status.String(),
		ModelParameters: r.ModelParams,
		Output:          r.Output.String,
		Created:         r.Created,
		Modified:        r.Modified,
	}

	for _, msg := range r.RenderedPrompt {
		out.RenderedPrompt = append(out.RenderedPrompt, ChatMessage{
			Role:    msg.Role.String(),
			Content: msg.Content,
		})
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

	if out.Page, err = NewPage(page.Page, len(page.ModelResults)); err != nil {
		return nil, err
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
