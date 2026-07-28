// Package archivev1 contains the data-transfer models needed to read legacy
// v1 backup archives. It intentionally has no database or store dependencies.
package archivev1

import (
	"bytes"
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/evaluation/scoring"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
	"go.rtnl.ai/ulid"
)

const Version = "v1"

// BaseModel is the common persisted identity and timestamp shape in v1 rows.
type BaseModel struct {
	ID       ulid.ULID `json:"id"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
}

// Model is deliberately an unconstrained archive DTO. Legacy database
// behavior such as Scan, Prepare, and SQL parameter construction is not part
// of v1 archive compatibility.
type Model any

// Entry identifies a legacy archive table and its JSON decoder.
type Entry struct {
	Table string
	New   func() Model
}

// Registry returns legacy tables in the order used by v1 archive hashes.
func Registry() []Entry {
	return []Entry{
		{Table: "users_v1", New: func() Model { return &User{} }},
		{Table: "llms_v1", New: func() Model { return &LLM{} }},
		{Table: "agents_v1", New: func() Model { return &Agent{} }},
		{Table: "tasks_v1", New: func() Model { return &Task{} }},
		{Table: "metrics_v1", New: func() Model { return &Metric{} }},
		{Table: "testcases_v1", New: func() Model { return &TestCase{} }},
		{Table: "business_aligned_objectives_v1", New: func() Model { return &BAO{} }},
		{Table: "experiments_v1", New: func() Model { return &Experiment{} }},
		{Table: "experiment_runs_v1", New: func() Model { return &Run{} }},
		{Table: "generations_v1", New: func() Model { return &Generation{} }},
		{Table: "experiment_run_tasks_v1", New: func() Model { return &RunTask{} }},
		{Table: "reviews_v1", New: func() Model { return &Review{} }},
		{Table: "feedback_v1", New: func() Model { return &Feedback{} }},
		{Table: "integrations_v1", New: func() Model { return &Integration{} }},
		{Table: "mcp_prompts_v1", New: func() Model { return &MCPPrompt{} }},
		{Table: "mcp_resources_v1", New: func() Model { return &MCPResource{} }},
		{Table: "mcp_tools_v1", New: func() Model { return &MCPTool{} }},
		{Table: "comments_v1", New: func() Model { return &Comment{} }},
		{Table: "media_v1", New: func() Model { return &Media{} }},
		{Table: "notifications_v1", New: func() Model { return &Notification{} }},
		{Table: "coffer_secrets_v1", New: func() Model { return &CofferSecret{} }},
		{Table: "coffer_keys_v1", New: func() Model { return &CofferKey{} }},
	}
}

// TableNames returns the canonical v1 table name followed by its historical
// unsuffixed spelling. Both forms occur in existing archives.
func TableNames(table string) []string {
	if len(table) > len("_v1") && table[len(table)-len("_v1"):] == "_v1" {
		return []string{table, table[:len(table)-len("_v1")]}
	}
	return []string{table}
}

// TableMatches reports whether a row envelope's type names the same table.
func TableMatches(canonical, actual string) bool {
	for _, name := range TableNames(canonical) {
		if name == actual {
			return true
		}
	}
	return false
}

// Lookup finds a registry entry by either the canonical or unsuffixed name.
func Lookup(table string) (Entry, bool) {
	for _, entry := range Registry() {
		if TableMatches(entry.Table, table) {
			return entry, true
		}
	}
	return Entry{}, false
}

// JSONB preserves raw JSON values from the v1 model package.
type JSONB []byte

func (j JSONB) MarshalJSON() ([]byte, error) {
	if len(bytes.TrimSpace(j)) == 0 {
		return []byte("null"), nil
	}
	return j, nil
}

func (j *JSONB) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*j = nil
		return nil
	}
	*j = append((*j)[:0], data...)
	return nil
}

type ModelParameters map[string]any
type Scores map[ulid.ULID]float64

type Prompt struct {
	Index    uint         `json:"index"`
	Role     horizon.Role `json:"role"`
	Template string       `json:"template"`
	Renderer render.Type  `json:"renderer"`
}

type Prompts []*Prompt

type ChatMessage struct {
	Role    horizon.Role `json:"role"`
	Content string       `json:"content"`
}

type MessagePrompt []*ChatMessage

func (p MessagePrompt) Transcript() string {
	var out []byte
	for i, message := range p {
		if i > 0 {
			out = append(out, '\n', '\n')
		}
		out = append(out, message.Content...)
	}
	return string(out)
}

type Option struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Icon  string  `json:"icon"`
}

type Options []Option

type User struct {
	BaseModel
	Name   string
	Email  string
	Avatar sql.NullString
	Cached sql.NullTime
}

type LLM struct {
	BaseModel
	Name              string
	Slug              string
	Description       string
	Provider          sql.NullString
	Author            sql.NullString
	DatePublished     sql.NullTime
	License           sql.NullString
	Endpoint          string
	APIKeyRef         sql.NullString
	Size              sql.NullString
	VocabSize         sql.NullString
	ContextSize       sql.NullString
	InputCost         sql.NullFloat64
	OutputCost        sql.NullFloat64
	TokensPerMinute   sql.NullInt64
	RequestsPerMinute sql.NullInt64
	Parameters        ModelParameters `json:"parameters,omitempty"`
}

func (m *LLM) GetParameters() ModelParameters {
	if m.Parameters == nil {
		return make(ModelParameters)
	}
	return m.Parameters
}

type Agent struct {
	BaseModel
	Name        string
	Description string
	Slug        string
	BAOID       ulid.NullULID
}

type Task struct {
	BaseModel
	AgentID     ulid.ULID
	Name        string
	Slug        string
	Description string
	State       enum.TaskState
	InputType   media.Type
	OutputType  media.Type
}

type Criterion struct {
	Name        string
	Description string
	Type        scoring.Scoring
	Widget      enum.Widget
	Options     Options
	MaxScore    float64
	MinScore    float64
	Step        float64
}

type Metric struct {
	BaseModel
	Criterion
	TaskID ulid.ULID
}

type TestCase struct {
	BaseModel
	TaskID       ulid.ULID       `json:"task_id"`
	Name         string          `json:"name"`
	InputContext horizon.Context `json:"input_context"`
	InputType    media.Type      `json:"input_type,omitempty"`
	Expected     string          `json:"expected,omitempty"`
	OutputType   media.Type      `json:"output_type,omitempty"`
}

type BAO struct {
	BaseModel
	AgentID    ulid.NullULID
	TaskID     ulid.NullULID
	Objectives string
	Status     enum.TaskStatus
	KPIs       JSONB
	EndUsers   []string
	Sponsor    JSONB
}

type Experiment struct {
	BaseModel
	Name                  string
	Slug                  string
	Status                enum.ExperimentStatus
	TaskID                ulid.ULID
	LLMID                 ulid.ULID
	Prompts               Prompts
	ModelParams           ModelParameters
	AvailableCapabilities *ExperimentCapabilities
}

type ExperimentCapabilities struct {
	Integration ulid.ULID   `json:"integration,omitempty"`
	Tools       []ulid.ULID `json:"tools,omitempty"`
	Resources   []ulid.ULID `json:"resources,omitempty"`
	Prompts     []ulid.ULID `json:"prompts,omitempty"`
}

type Run struct {
	BaseModel
	ExperimentID     ulid.ULID
	Status           enum.TaskStatus
	InputTokens      int64
	OutputTokens     int64
	TotalCost        float64
	EnergyCost       float64
	InferenceLatency time.Duration
	Completed        int64
	Failed           int64
	Canceled         int64
	Scores           map[ulid.ULID]any
}

type RunTask struct {
	RunID        ulid.ULID
	TestCaseID   ulid.ULID
	GenerationID ulid.NullULID
	Status       enum.TaskStatus
	Error        sql.NullString
	Created      time.Time
	Modified     time.Time
}

type Generation struct {
	BaseModel
	TaskID         ulid.ULID
	ExperimentID   ulid.ULID
	Name           string
	LLMSlug        string
	ModelParams    ModelParameters
	RenderedPrompt MessagePrompt
	Output         string
	OutputType     media.Type
	Error          sql.NullString
	InputTokens    int64
	OutputTokens   int64
	TotalTokens    int64
	InferenceStart time.Time
	Latency        time.Duration
	APICost        float64
	EnergyCost     float64
	Scores         Scores
}

type Review struct {
	BaseModel
	ExperimentID ulid.ULID
	UserID       ulid.ULID
	Status       enum.ReviewStatus
	NextCase     ulid.ULID
	Completed    int64
	Total        int64
}

type Feedback struct {
	BaseModel
	GenerationID ulid.ULID
	UserID       ulid.ULID
	ExperimentID ulid.NullULID
	TestCaseID   ulid.NullULID
	ReviewID     ulid.NullULID
	RunID        ulid.NullULID
	Scores       Scores
}

type Integration struct {
	BaseModel
	Meta            JSONB
	Name            string
	Endpoint        string
	Category        string
	ProtocolVersion string
	Capabilities    *Capabilities
	ServerInfo      JSONB
	Instructions    sql.NullString
	Status          types.Status
	LastRefresh     sql.NullTime
}

type Capabilities struct {
	Completions  JSONB
	Experimental JSONB
	Logging      JSONB
	Prompts      *PromptCapability
	Resources    *ResourceCapability
	Tools        *ToolCapability
}

type PromptCapability struct {
	ListChanged bool
}

type ResourceCapability struct {
	ListChanged bool
	Subscribe   bool
}

type ToolCapability struct {
	ListChanged bool
}

type MCPPrompt struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Name          string
	Title         string
	Description   string
	Arguments     PromptArguments
}

type PromptArgument struct {
	Description string
	Name        string
	Required    bool
	Title       string
}

type PromptArguments []PromptArgument

type MCPResource struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Description   string
	MimeType      string
	Name          string
	Size          int64
	Title         string
	URI           string
	Annotations   *Annotations
}

type Annotations struct {
	Audience     []Role
	LastModified string
	Priority     float64
}

type Role string

type MCPTool struct {
	BaseModel
	IntegrationID ulid.ULID
	Meta          JSONB
	Description   string
	Name          string
	Title         string
	InputSchema   JSONB
	OutputSchema  JSONB
	Annotations   *ToolAnnotations
}

type ToolAnnotations struct {
	DestructiveHint bool
	IdempotentHint  bool
	OpenWorldHint   bool
	ReadOnlyHint    bool
	Title           string
}

type Comment struct {
	BaseModel
	ObjectID   ulid.ULID
	ObjectType enum.ContentType
	UserID     ulid.ULID
	Content    string
	ReplyTo    ulid.NullULID
}

type Media struct {
	BaseModel
	Name          string
	Description   sql.NullString
	URI           string
	ContentType   string
	FileSize      int64
	Checksum      []byte
	CreatedBy     ulid.NullULID
	ConvertedFrom ulid.NullULID
}

type Notification struct {
	BaseModel
	SenderID    ulid.NullULID
	RecipientID ulid.ULID
	Type        enum.NotificationType
	Title       string
	Message     string
	IsRead      bool
	Reference   enum.NullNotificationReference
	ReferenceID ulid.NullULID
}

type CofferSecret struct {
	Namespace  string
	ID         ulid.ULID
	Ciphertext []byte
	KeyID      []byte
	Created    time.Time
	Modified   time.Time
}

type CofferKey struct {
	KeyID         []byte
	Namespace     string
	LockerEdition string
	Shibboleth    []byte
	Retired       sql.NullTime
	Created       time.Time
}
