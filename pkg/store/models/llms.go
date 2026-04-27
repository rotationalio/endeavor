package models

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
)

// An LLM is used to generate outputs for a test case.
type LLM struct {
	BaseModel
	Name              string          // Name of the model
	Slug              string          // Slug name used to identify the model in the provider's API
	Description       string          // Brief description of the model
	Provider          sql.NullString  // The provider used to access the model (e.g. OpenRouter, HuggingFace, etc.)
	Author            sql.NullString  // The author of the model (e.g. OpenAI, Google, etc.)
	DatePublished     sql.NullTime    // Date the model was published
	License           sql.NullString  // License terms for the model
	Endpoint          string          // The endpoint for the model API for custom models
	APIKeyRef         sql.NullString  // Reference to the API key used to access the model
	Size              sql.NullString  // String representing the number of parameters in the model
	VocabSize         sql.NullString  // String representing the size of the model's vocabulary
	ContextSize       sql.NullString  // String representing the context size of the model
	InputCost         sql.NullFloat64 // Cost per million input tokens in USD
	OutputCost        sql.NullFloat64 // Cost per million output tokens in USD
	TokensPerMinute   sql.NullInt64   // Allowed tokens per minute for the model
	RequestsPerMinute sql.NullInt64   // Allowed requests per minute for the model
	parameters        ModelParameters // Cached generation parameters for the model
	apiKey            *string         // Cached API key for accessing the model
}

type LLMPage struct {
	Page
	LLMs []*LLM
}

var _ Model = (*LLM)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (m *LLM) Scan(scanner Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.Name,
		&m.Slug,
		&m.Description,
		&m.Provider,
		&m.Author,
		&m.DatePublished,
		&m.License,
		&m.Endpoint,
		&m.APIKeyRef,
		&m.Size,
		&m.VocabSize,
		&m.ContextSize,
		&m.InputCost,
		&m.OutputCost,
		&m.TokensPerMinute,
		&m.RequestsPerMinute,
		&m.Created,
		&m.Modified,
	)
}

func (m *LLM) ScanSummary(scanner Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.Name,
		&m.Slug,
		&m.Description,
		&m.Provider,
		&m.Size,
		&m.Created,
		&m.Modified,
	)
}

func (m *LLM) Params() []any {
	return []any{
		m.ID,
		m.Name,
		m.Slug,
		m.Description,
		m.Provider,
		m.Author,
		m.DatePublished,
		m.License,
		m.Endpoint,
		m.APIKeyRef,
		m.Size,
		m.VocabSize,
		m.ContextSize,
		m.InputCost,
		m.OutputCost,
		m.TokensPerMinute,
		m.RequestsPerMinute,
		m.Created,
		m.Modified,
	}
}

func (m *LLM) UpdateParams() []any {
	return []any{
		m.Name,
		m.Slug,
		m.Description,
		m.Provider,
		m.Author,
		m.DatePublished,
		m.License,
		m.Endpoint,
		m.APIKeyRef,
		m.Size,
		m.VocabSize,
		m.ContextSize,
		m.InputCost,
		m.OutputCost,
		m.TokensPerMinute,
		m.RequestsPerMinute,
		m.Modified,
		m.ID,
	}
}

//===========================================================================
// Associations
//===========================================================================

func (m *LLM) SetParameters(params ModelParameters) {
	m.parameters = params
}

func (m *LLM) GetParameters() ModelParameters {
	if m.parameters == nil {
		return make(ModelParameters)
	}
	return m.parameters
}

func (m *LLM) APIKey() string {
	if m.apiKey != nil {
		return *m.apiKey
	}

	if m.APIKeyRef.Valid {
		if apiKey, ok := os.LookupEnv(m.APIKeyRef.String); ok {
			m.apiKey = &apiKey
			return *m.apiKey
		}
	}
	return ""
}

type ModelParameters map[string]any
type MessagePrompt []*ChatMessage

func (m MessagePrompt) Messages() []*ai.ChatMessage {
	messages := make([]*ai.ChatMessage, 0, len(m))
	for _, msg := range m {
		messages = append(messages, &ai.ChatMessage{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}
	return messages
}

type ChatMessage struct {
	Role    horizon.Role `json:"role"`    // The role of the message (e.g. user, assistant)
	Content string       `json:"content"` // The content of the message
}

func (p ModelParameters) Scan(src interface{}) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), &p)
	case []byte:
		return json.Unmarshal(v, &p)
	}

	return fmt.Errorf("cannot scan %T into model parameters", src)
}

func (p ModelParameters) Value() (driver.Value, error) {
	return json.Marshal(p)
}

func (m *MessagePrompt) Scan(src interface{}) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), &m)
	case []byte:
		return json.Unmarshal(v, &m)
	}

	return fmt.Errorf("cannot scan %T into message prompt", src)
}

func (m MessagePrompt) Value() (driver.Value, error) {
	return json.Marshal(m)
}

// Prints one message per line as a chat transcript (ex: 'User: Hello World!').
func (m MessagePrompt) Transcript() string {
	var sb strings.Builder
	for i, msg := range m.Messages() {
		if i != 0 {
			sb.WriteString("\n\n")
		}

		sb.WriteString(msg.Content)
	}
	return sb.String()
}
