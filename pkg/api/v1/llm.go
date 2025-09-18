package api

import (
	"net/url"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type LLM struct {
	ID                ulid.ULID `json:"id,omitempty"`
	Name              string    `json:"name,omitempty"`
	Description       string    `json:"description,omitempty"`
	Provider          string    `json:"provider,omitempty"`
	Author            string    `json:"author,omitempty"`
	DatePublished     time.Time `json:"date_published"`
	LicenseTerms      string    `json:"license_terms,omitempty"`
	Slug              string    `json:"slug"`
	Endpoint          string    `json:"endpoint,omitempty"`
	APIKeyRef         string    `json:"api_key_ref,omitempty"`
	NumParameters     string    `json:"num_parameters,omitempty"`
	VocabSize         string    `json:"vocab_size,omitempty"`
	ContextSize       string    `json:"context_size,omitempty"`
	InputCost         float64   `json:"input_cost,omitempty"`
	OutputCost        float64   `json:"output_cost,omitempty"`
	TokensPerMinute   int64     `json:"tokens_per_minute,omitempty"`
	RequestsPerMinute int64     `json:"requests_per_minute,omitempty"`
	Created           time.Time `json:"created"`
	Modified          time.Time `json:"modified"`
}

type LLMList struct {
	Page *Page  `json:"page"`
	LLMs []*LLM `json:"llms"`
}

type LLMListQuery struct {
	PageQuery
}

func NewLLM(m *models.LLM) (llm *LLM, err error) {
	llm = &LLM{
		ID:                m.ID,
		Name:              m.Name,
		Description:       m.Description,
		Provider:          m.Provider,
		Author:            m.Author,
		DatePublished:     m.DatePublished,
		LicenseTerms:      m.LicenseTerms,
		Slug:              m.Slug,
		Endpoint:          m.Endpoint,
		APIKeyRef:         m.APIKeyRef,
		NumParameters:     m.NumParameters,
		VocabSize:         m.VocabSize,
		ContextSize:       m.ContextSize,
		InputCost:         m.InputCost,
		OutputCost:        m.OutputCost,
		TokensPerMinute:   m.TokensPerMinute,
		RequestsPerMinute: m.RequestsPerMinute,
		Created:           m.Created,
		Modified:          m.Modified,
	}

	return llm, nil
}

func NewLLMList(page *models.LLMPage) (out *LLMList, err error) {
	out = &LLMList{
		LLMs: make([]*LLM, 0, len(page.LLMs)),
	}

	if out.Page, err = NewPage(page.Page, len(page.LLMs)); err != nil {
		return nil, err
	}

	for _, m := range page.LLMs {
		var llm *LLM
		if llm, err = NewLLM(m); err != nil {
			return nil, err
		}
		out.LLMs = append(out.LLMs, llm)
	}

	return out, nil
}

// Convert the API type to the database model
func (m *LLM) Model() *models.LLM {
	return &models.LLM{
		BaseModel: models.BaseModel{
			ID:       m.ID,
			Created:  m.Created,
			Modified: m.Modified,
		},
		Name:              m.Name,
		Description:       m.Description,
		Provider:          m.Provider,
		Author:            m.Author,
		DatePublished:     m.DatePublished,
		LicenseTerms:      m.LicenseTerms,
		Slug:              m.Slug,
		Endpoint:          m.Endpoint,
		APIKeyRef:         m.APIKeyRef,
		NumParameters:     m.NumParameters,
		VocabSize:         m.VocabSize,
		ContextSize:       m.ContextSize,
		InputCost:         m.InputCost,
		OutputCost:        m.OutputCost,
		TokensPerMinute:   m.TokensPerMinute,
		RequestsPerMinute: m.RequestsPerMinute,
	}
}

// Validate a model
func (m *LLM) Validate(create bool) (err error) {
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
	Name            string         `json:"name,omitempty"`
	Status          string         `json:"status"`
	LLM             *LLM           `json:"llm"`
	ModelParameters map[string]any `json:"model_parameters,omitempty"`
	RenderedPrompt  []ChatMessage  `json:"rendered_prompt"`
	Output          string         `json:"output"`
	OutputType      string         `json:"output_type"`
	Error           string         `json:"error,omitempty"`
	InputTokens     int64          `json:"input_tokens"`
	OutputTokens    int64          `json:"output_tokens"`
	TotalTokens     int64          `json:"total_tokens"`
	InferenceStart  time.Time      `json:"inference_start"`
	Latency         time.Duration  `json:"latency"`
	APICost         float64        `json:"api_cost"`
	EnergyCost      float64        `json:"energy_cost"`
	Comments        []Comment      `json:"comments"`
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

type GenerationListQuery struct {
	PageQuery
}

func NewGeneration(r *models.Generation) (out *Generation, err error) {
	out = &Generation{
		ID:              r.ID,
		Name:            r.Name,
		Status:          r.Status.String(),
		ModelParameters: r.ModelParams,
		RenderedPrompt:  make([]ChatMessage, 0, len(r.RenderedPrompt)),
		Output:          r.Output,
		OutputType:      r.OutputType.String(),
		Error:           r.Error,
		InputTokens:     r.InputTokens,
		OutputTokens:    r.OutputTokens,
		TotalTokens:     r.TotalTokens,
		InferenceStart:  r.InferenceStart,
		Latency:         r.Latency,
		APICost:         r.APICost,
		EnergyCost:      r.EnergyCost,
		Comments:        make([]Comment, 0, len(r.Comments)),
		Created:         r.Created,
		Modified:        r.Modified,
	}

	for _, msg := range r.RenderedPrompt {
		out.RenderedPrompt = append(out.RenderedPrompt, ChatMessage{
			Role:    msg.Role.String(),
			Content: msg.Content,
		})
	}

	for _, c := range r.Comments {
		out.Comments = append(out.Comments, NewComment(&c))
	}

	// TODO: Populate model info

	return out, nil
}

func NewGenerationList(page *models.GenerationPage) (out *GenerationList, err error) {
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
		Name:           g.Name,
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

	if out.OutputType, err = enum.ParseMimeType(g.OutputType); err != nil {
		return nil, err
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

	if g.LLM == nil {
		err = ValidationError(err, MissingField("llm"))
	} else if g.LLM.ID.IsZero() {
		err = ValidationError(err, MissingField("llm.id"))
	}

	if len(g.RenderedPrompt) == 0 {
		err = ValidationError(err, MissingField("rendered_prompt"))
	}

	if _, verr := enum.ParseTaskStatus(g.Status); verr != nil {
		err = ValidationError(err, IncorrectField("status", verr.Error()))
	}

	return err
}
