package horizon

import (
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/region"
	"go.rtnl.ai/x/semver"
)

//============================================================================
// Type Structs
//============================================================================

type Agents []Agent

type Agent struct {
	ID           ulid.ULID    `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`                            // The database-specific ID of the agent
	Slug         string       `json:"slug" yaml:"slug" msg:"slug"`                                                    // The slug of the agent for the URL component
	Name         string       `json:"name" yaml:"name" msg:"name"`                                                    // The name of the agent
	Description  string       `json:"description,omitempty" yaml:"description,omitempty" msg:"description,omitempty"` // The description of the agent
	Environments Environments `json:"environments" yaml:"environments" msg:"environments"`                            // The environments of the agent
}

type Tasks []Task

type Task struct {
	ID           ulid.ULID      `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`                               // The ID of the task
	Slug         string         `json:"slug" yaml:"slug" msg:"slug"`                                                       // The slug of the task
	Name         string         `json:"name" yaml:"name" msg:"name"`                                                       // The name of the task
	Description  string         `json:"description,omitempty" yaml:"description,omitempty" msg:"description,omitempty"`    // The description of the task
	Version      semver.Version `json:"version" yaml:"version" msg:"version"`                                              // The version of the task
	Input        Schema         `json:"input,omitempty" yaml:"input,omitempty" msg:"input,omitempty"`                      // The input schema of the task
	Output       Schema         `json:"output" yaml:"output" msg:"output"`                                                 // The output type of the task
	LLM          LLM            `json:"llm" yaml:"llm" msg:"llm"`                                                          // The LLM used for the task
	Prompts      Prompts        `json:"prompts" yaml:"prompts" msg:"prompts"`                                              // The prompts used for the task
	Clients      []ClientConfig `json:"clients,omitempty" yaml:"clients,omitempty" msg:"clients,omitempty"`                // The clients used for the task
	Capabilities *Capabilities  `json:"capabilities,omitempty" yaml:"capabilities,omitempty" msg:"capabilities,omitempty"` // The capabilities enabled for the task
}

type Environments []Environment

type Environment struct {
	ID      ulid.ULID      `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`             // the ID of the environment
	Slug    string         `json:"slug,omitempty" yaml:"slug,omitempty" msg:"slug,omitempty"`       // the slug of the environment
	Name    string         `json:"name" yaml:"name" msg:"name"`                                     // production, staging, development, etc.
	Version semver.Version `json:"version" yaml:"version" msg:"version"`                            // the current, global version of the environment
	Region  region.Info    `json:"region,omitempty" yaml:"region,omitempty" msg:"region,omitempty"` // the region of the environment (only regionID and cluster need be specified)
	Tasks   []TaskVersion  `json:"tasks" yaml:"tasks" msg:"tasks"`                                  // the tasks available in the environment and their versions
}

type TaskVersion struct {
	ID      ulid.ULID      `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"` // the ID of the task version
	Slug    string         `json:"slug" yaml:"slug" msg:"slug"`                         // the slug of the task version
	Version semver.Version `json:"version" yaml:"version" msg:"version"`                // the specified version of the task
}

type LLM struct {
	Slug   string         `json:"slug" yaml:"slug" msg:"slug"`                                     // The slug of the model
	Params map[string]any `json:"params,omitempty" yaml:"params,omitempty" msg:"params,omitempty"` // The parameters for the model
}

type Prompts []Prompt

type Prompt struct {
	Index    uint                `json:"index" yaml:"index" msg:"index"`          // prompt order in the sequence
	Role     enum.RoleType       `json:"role" yaml:"role" msg:"role"`             // prompt role (user, assistant, system)
	Template string              `json:"template" yaml:"template" msg:"template"` // prompt template
	Renderer enum.TemplateFormat `json:"renderer" yaml:"renderer" msg:"renderer"` // prompt template format (f-string, jinja, go)
}

type Schema struct {
	Name     string         `json:"name,omitempty" yaml:"name,omitempty" msg:"name,omitempty"`       // The name of the schema
	MimeType enum.MimeType  `json:"mimetype" yaml:"mimetype" msg:"mimetype"`                         // The MIME type of the schema
	Version  semver.Version `json:"version" yaml:"version" msg:"version"`                            // The version of the schema
	URI      string         `json:"uri,omitempty" yaml:"uri,omitempty" msg:"uri,omitempty"`          // The URI of the schema definition (usually JSON)
	Schema   string         `json:"schema,omitempty" yaml:"schema,omitempty" msg:"schema,omitempty"` // The schema definition (usually JSON)
}

// ClientConfig is the configuration for a client (MCP, inference, etc.).
type ClientConfig struct {
	ID          ulid.ULID       `json:"id" yaml:"id" msg:"id"`                                                          // The ID of the client
	Type        enum.ClientType `json:"type" yaml:"type" msg:"type"`                                                    // The type of the client
	Name        string          `json:"name" yaml:"name" msg:"name"`                                                    // The name of the client
	Endpoint    string          `json:"endpoint" yaml:"endpoint" msg:"endpoint"`                                        // The endpoint URL of the client
	Credentials *Credentials    `json:"credentials,omitempty" yaml:"credentials,omitempty" msg:"credentials,omitempty"` // The optional credentials of the client
}

// Credentials is a union of all the possible credential types.
// SECURITY NOTE: The credentials are stored and exported in plain text!
type Credentials struct {
	Type enum.CredentialsType `json:"type" yaml:"type" msg:"type"`

	// enum.CredentialsTypeAPIKey
	APIKey string `json:"apikey,omitempty" yaml:"apikey,omitempty" msg:"apikey,omitempty"`

	// enum.CredentialsTypeToken
	Token string `json:"token,omitempty" yaml:"token,omitempty" msg:"token,omitempty"`

	// enum.CredentialsTypeBasic
	Username string `json:"username,omitempty" yaml:"username,omitempty" msg:"username,omitempty"`
	Password string `json:"password,omitempty" yaml:"password,omitempty" msg:"password,omitempty"`

	// enum.CredentialsTypeOAuth2Client
	ClientID     string `json:"client_id,omitempty" yaml:"clientID,omitempty" msg:"clientID,omitempty"`
	ClientSecret string `json:"client_secret,omitempty" yaml:"clientSecret,omitempty" msg:"clientSecret,omitempty"`

	// enum.CredentialsTypeOAuth2Refresh
	RefreshToken string `json:"refresh_token,omitempty" yaml:"refreshToken,omitempty" msg:"refreshToken,omitempty"`
}

type Capabilities struct {
	Tools     []string `json:"tools,omitempty" yaml:"tools,omitempty" msg:"tools,omitempty"`             // The tools enabled for the task
	Resources []string `json:"resources,omitempty" yaml:"resources,omitempty" msg:"resources,omitempty"` // The resources enabled for the task
	Prompts   []string `json:"prompts,omitempty" yaml:"prompts,omitempty" msg:"prompts,omitempty"`       // The prompts enabled for the task
}

//============================================================================
// Serialization and Deserialization
//============================================================================

// Serialize serializes the HorizonTask to a JSON byte slice.
func (h *Task) Serialize() ([]byte, error) {
	return json.Marshal(h)
}

// Deserialize deserializes the HorizonTask from a JSON byte slice.
func (h *Task) Deserialize(data []byte) error {
	return json.Unmarshal(data, h)
}
