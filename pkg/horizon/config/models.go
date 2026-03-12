package config

import (
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

//============================================================================
// Horizon Task and Related Types
//============================================================================

type HorizonTask struct {
	ID                    ulid.ULID              `json:"id"`                               // The ID of the task
	Name                  string                 `json:"name"`                             // The name of the task
	Description           string                 `json:"description,omitempty"`            // The description of the task
	Environment           Environment            `json:"environment"`                      // The environment of the task
	InputType             enum.MimeType          `json:"input_type"`                       // The input type of the task
	InputSchema           string                 `json:"input_schema,omitempty"`           // The input schema of the task
	OutputType            enum.MimeType          `json:"output_type"`                      // The output type of the task
	OutputSchema          string                 `json:"output_schema,omitempty"`          // The output schema of the task
	LLM                   LLM                    `json:"llm"`                              // The LLM used for the task
	Prompts               Prompts                `json:"prompts"`                          // The prompts used for the task
	Clients               []ClientConfig         `json:"clients"`                          // The clients used for the task
	AvailableCapabilities *AvailableCapabilities `json:"available_capabilities,omitempty"` // The capabilities enabled for the task
}

type Environment struct {
	Name    string `json:"name"`    // production, staging, development, etc.
	Version uint   `json:"version"` // 1, 2, 3, etc.
}

type LLM struct {
	Slug        string         `json:"slug"`                   // The slug of the model
	ModelParams map[string]any `json:"model_params,omitempty"` // The parameters for the model
}

type Prompts []Prompt

type Prompt struct {
	Index    uint                `json:"index"`    // prompt order in the sequence
	Role     enum.RoleType       `json:"role"`     // prompt role (user, assistant, system)
	Template string              `json:"template"` // prompt template
	Renderer enum.TemplateFormat `json:"renderer"` // prompt template format (f-string, jinja, go)
}

type AvailableCapabilities struct {
	Tools     []string `json:"tools,omitempty"`     // The tools enabled for the task
	Resources []string `json:"resources,omitempty"` // The resources enabled for the task
	Prompts   []string `json:"prompts,omitempty"`   // The prompts enabled for the task
}

//============================================================================
// Client Configuration
//============================================================================

// ClientConfig is the configuration for a client (MCP, inference, etc.).
type ClientConfig struct {
	ID          ulid.ULID       `json:"id"`                    // The ID of the client
	Type        enum.ClientType `json:"client_type"`           // The type of the client
	Name        string          `json:"name"`                  // The name of the client
	Endpoint    string          `json:"endpoint"`              // The endpoint URL of the client
	Credentials *Credentials    `json:"credentials,omitempty"` // The optional credentials of the client
}

// Credentials is a union of all the possible credential types.
// SECURITY NOTE: The credentials are stored and exported in plain text!
type Credentials struct {
	Type enum.CredentialsType `json:"type"`

	// enum.CredentialsTypeAPIKey
	APIKey string `json:"api_key,omitempty"`

	// enum.CredentialsTypeToken
	Token string `json:"token,omitempty"`

	// enum.CredentialsTypeBasic
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`

	// enum.CredentialsTypeOAuth2Client
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`

	// enum.CredentialsTypeOAuth2Refresh
	RefreshToken string `json:"refresh_token,omitempty"`
}

//============================================================================
// Serialization and Deserialization
//============================================================================

// Serialize serializes the HorizonTask to a JSON byte slice.
func (h *HorizonTask) Serialize() ([]byte, error) {
	return json.Marshal(h)
}

// Deserialize deserializes the HorizonTask from a JSON byte slice.
func (h *HorizonTask) Deserialize(data []byte) error {
	return json.Unmarshal(data, h)
}
