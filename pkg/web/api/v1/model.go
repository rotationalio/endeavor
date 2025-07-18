package api

import (
	"net/url"
	"strings"
	"time"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Model struct {
	ID            ulid.ULID `json:"id,omitempty"`
	Name          string    `json:"name,omitempty"`
	Description   string    `json:"description,omitempty"`
	Provider      string    `json:"provider,omitempty"`
	Author        string    `json:"author,omitempty"`
	Slug          string    `json:"slug"`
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
		Author:        m.Author,
		Slug:          m.Slug,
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
		Author:        m.Author,
		Slug:          m.Slug,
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

	if m.Slug == "" {
		err = ValidationError(err, MissingField("slug"))
	}

	parts := strings.Split(m.Slug, "/")
	if len(parts) < 2 {
		err = ValidationError(err, IncorrectField("slug", "slug must be in the format 'author/name'"))
	} else {
		if m.Author == "" {
			m.Author = parts[0]
		}

		if m.Name == "" {
			m.Name = parts[1]
		}
	}

	// Should be able to parse endpoint if provided
	if m.Endpoint != "" {
		// TODO: This is a pretty permissive check, what endpoint formats are valid?
		if _, verr := url.Parse(m.Endpoint); verr != nil {
			err = ValidationError(err, IncorrectField("endpoint", verr.Error()))
		}
	}

	// TODO: These can be retrieved from the model provider
	if m.Provider == "" {
		m.Provider = "OpenRouter"
	}

	if m.Description == "" {
		m.Description = "A model hosted by " + m.Provider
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
	Error           string         `json:"error,omitempty"`
	InputTokens     int64          `json:"input_tokens,omitempty"`
	OutputTokens    int64          `json:"output_tokens,omitempty"`
	TotalTokens     int64          `json:"total_tokens,omitempty"`
	InferenceStart  time.Time      `json:"inference_start,omitempty"`
	InferenceEnd    time.Time      `json:"inference_end,omitempty"`
	APICost         float64        `json:"api_cost,omitempty"`
	EnergyCost      float64        `json:"energy_cost,omitempty"`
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
		Error:           r.Error.String,
		InputTokens:     r.InputTokens.Int64,
		OutputTokens:    r.OutputTokens.Int64,
		TotalTokens:     r.TotalTokens.Int64,
		InferenceStart:  r.InferenceStart.Time,
		InferenceEnd:    r.InferenceEnd.Time,
		APICost:         r.APICost.Float64,
		EnergyCost:      r.EnergyCost.Float64,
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
