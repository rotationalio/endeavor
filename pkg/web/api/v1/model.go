package api

import (
	"net/url"
	"strings"
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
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

func NewModel(m *models.LLM) *Model {
	return &Model{
		ID:            m.ID,
		Name:          m.Name,
		Description:   m.Description,
		Provider:      m.Provider,
		Author:        m.Author,
		Slug:          m.Slug,
		Endpoint:      m.Endpoint,
		NumParameters: m.NumParameters,
		VocabSize:     m.VocabSize,
		ContextSize:   m.ContextSize,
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
func (m *Model) Model() *models.LLM {
	return &models.LLM{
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
		Endpoint:      m.Endpoint,
		NumParameters: m.NumParameters,
		VocabSize:     m.VocabSize,
		ContextSize:   m.ContextSize,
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

type Generation struct {
	ID              ulid.ULID      `json:"id"`
	Status          string         `json:"status"`
	ModelInfo       *Model         `json:"model"`
	ModelParameters map[string]any `json:"model_parameters,omitempty"`
	RenderedPrompt  []ChatMessage  `json:"rendered_prompt"`
	Output          string         `json:"output"`
	Error           string         `json:"error,omitempty"`
	InputTokens     int64          `json:"input_tokens"`
	OutputTokens    int64          `json:"output_tokens"`
	TotalTokens     int64          `json:"total_tokens"`
	InferenceStart  time.Time      `json:"inference_start"`
	Latency         time.Duration  `json:"latency"`
	APICost         float64        `json:"api_cost"`
	EnergyCost      float64        `json:"energy_cost"`
	Created         time.Time      `json:"created"`
	Modified        time.Time      `json:"modified"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type GenerationList struct {
	Page        *Page         `json:"page"`
	Generations []*Generation `json:"generations"`
}

type GenerationtListQuery struct {
	PageQuery
}

func NewGeneration(r *models.Generation) (out *Generation, err error) {
	out = &Generation{
		ID:              r.ID,
		ModelParameters: r.ModelParams,
		Output:          r.Output,
		Error:           r.Error,
		InputTokens:     r.InputTokens,
		OutputTokens:    r.OutputTokens,
		TotalTokens:     r.TotalTokens,
		InferenceStart:  r.InferenceStart,
		Latency:         r.Latency,
		APICost:         r.APICost,
		EnergyCost:      r.EnergyCost,
		Created:         r.Created,
		Modified:        r.Modified,
	}

	for _, msg := range r.RenderedPrompt {
		out.RenderedPrompt = append(out.RenderedPrompt, ChatMessage{
			Role:    msg.Role.String(),
			Content: msg.Content,
		})
	}

	// TODO: Populate model info

	return out, nil
}

func NewGenerationList(page *models.GenerationsPage) (out *GenerationList, err error) {
	out = &GenerationList{
		Generations: make([]*Generation, 0, len(page.Generations)),
	}

	if out.Page, err = NewPage(page.Page, len(page.Generations)); err != nil {
		return nil, err
	}

	for _, r := range page.Generations {
		var result *Generation
		if result, err = NewGeneration(r); err != nil {
			return nil, err
		}
		out.Generations = append(out.Generations, result)
	}

	return out, nil
}

func (g *Generation) Model() (out *models.Generation, err error) {
	out = &models.Generation{
		BaseModel: models.BaseModel{
			ID:       g.ID,
			Created:  g.Created,
			Modified: g.Modified,
		},
		ModelParams:    g.ModelParameters,
		RenderedPrompt: make([]*models.ChatMessage, 0, len(g.RenderedPrompt)),
		Output:         g.Output,
		Error:          g.Error,
		InputTokens:    g.InputTokens,
		OutputTokens:   g.OutputTokens,
		TotalTokens:    g.TotalTokens,
		InferenceStart: g.InferenceStart,
		Latency:        g.Latency,
		APICost:        g.APICost,
		EnergyCost:     g.EnergyCost,
	}

	for _, msg := range g.RenderedPrompt {
		cm := &models.ChatMessage{
			Content: msg.Content,
		}
		if cm.Role, err = enum.ParseRoleType(msg.Role); err != nil {
			return nil, err
		}
		out.RenderedPrompt = append(out.RenderedPrompt, cm)
	}

	return out, nil
}

func (g *Generation) Validate(create bool) (err error) {
	if create && !g.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}

	if g.ModelInfo == nil {
		err = ValidationError(err, MissingField("model_info"))
	} else if g.ModelInfo.ID.IsZero() {
		err = ValidationError(err, MissingField("model_info.id"))
	}

	if len(g.RenderedPrompt) == 0 {
		err = ValidationError(err, MissingField("rendered_prompt"))
	}

	if _, verr := enum.ParseTaskStatus(g.Status); verr != nil {
		err = ValidationError(err, IncorrectField("status", verr.Error()))
	}

	return err
}
