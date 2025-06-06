package tasks

import "encoding/json"

const (
	GenerateTextTask = "generate_text"
)

// TaskMessages can be encoded into a map[string]any for serialization.
type TaskMessage interface {
	Name() string
	Args() []any
	Kwargs() (map[string]any, error)
}

// This file defines the common message structures for task processing, which must be
// kept in sync with the task definitions in launchpad.

type GenerateTextMessage struct {
	Provider        string              `json:"provider"`         // The AI provider to use for text generation
	ProviderURL     string              `json:"provider_url"`     // The URL of the provider for self-hosted models
	Model           string              `json:"model"`            // The model to use for text generation
	ModelParameters map[string]any      `json:"model_parameters"` // Generation parameters to send to the model
	Messages        []map[string]string `json:"messages"`         // Prior messages in the conversation (the prompt)
}

func (m *GenerateTextMessage) Name() string {
	return GenerateTextTask
}

func (m *GenerateTextMessage) Args() []any {
	return []any{
		m.Provider,
		m.ProviderURL,
		m.Model,
		m.ModelParameters,
		m.Messages,
	}
}

func (m *GenerateTextMessage) Kwargs() (out map[string]any, err error) {
	var data []byte
	if data, err = json.Marshal(m); err != nil {
		return nil, err
	}

	if err = json.Unmarshal(data, &out); err != nil {
		return nil, err
	}

	return out, nil
}
