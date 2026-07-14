package compass

import (
	"context"
	"errors"

	"go.rtnl.ai/ulid"
)

// FIXME: shims for v1 Compass API were added here to keep things unbroken until v2 Compass API is implemented.

// Client defines the client interface for the API.
type Client interface {
	GenerateDomain(ctx context.Context, in *GenerateDomainRequest) (*GenerateDomainResponse, error)
	GenerateAgentPreview(ctx context.Context, in *GenerateAgentPreviewRequest) (*GenerateAgentPreviewResponse, error)
	GenerateTasksAndMetrics(ctx context.Context, in *GenerateTasksAndMetricsRequest) (*GenerateTasksAndMetricsResponse, error)
	GenerateTestCases(ctx context.Context, in *GenerateTestCasesRequest) (*GenerateTestCasesResponse, error)
	GenerateExperiments(ctx context.Context, in *GenerateExperimentsRequest) (*GenerateExperimentsResponse, error)
}

type GenerateDomainRequest struct {
	Document string `json:"document"`
}

type GenerateDomainResponse struct {
	Domain      string `json:"domain"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Document    string `json:"document"`
}

type GenerateAgentPreviewRequest struct {
	Document    string `json:"document"`
	Domain      string `json:"domain"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type GenerateAgentPreviewResponse struct {
	Objectives  string   `json:"objectives"`
	Status      string   `json:"status"`
	KPIs        []KPI    `json:"kpis"`
	EndUsers    []string `json:"end_users"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
}

type KPI struct {
	Criteria string `json:"criteria"`
	Status   string `json:"status"`
}

type BusinessCase struct {
	Objectives string   `json:"objectives"`
	Status     string   `json:"status"`
	KPIs       []KPI    `json:"kpis"`
	EndUsers   []string `json:"end_users"`
}

type GenerateTasksAndMetricsRequest struct {
	Document string       `json:"document"`
	Domain   string       `json:"domain"`
	Task0    BusinessCase `json:"task0"`
}

type Task struct {
	Task            string   `json:"task"`
	TaskDescription string   `json:"taskDescription"`
	TaskOutputType  string   `json:"taskOutputType"`
	Metrics         []Metric `json:"metrics"`
}

type Metric struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

type GenerateTasksAndMetricsResponse struct {
	Tasks []Task `json:"tasks"`
}

type CompassMetric struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CompassTask struct {
	ID          ulid.ULID        `json:"id,omitempty"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Metrics     []*CompassMetric `json:"metrics,omitempty"`
}

type TasksAndMetrics struct {
	Tasks []*CompassTask `json:"tasks"`
}

type CompassTasksAndMetricsResponse struct {
	Tasks []*CompassTask `json:"tasks"`
}

type GenerateTestCasesRequest struct {
	Domain   string       `json:"domain"`
	Document string       `json:"document"`
	Task0    BusinessCase `json:"task0"`
	Task1    Task         `json:"task1"`
}

type CreateCompassTestCasesRequest struct {
	TestCasesGroups []*CreateCompassTestCasesTaskGroup `json:"test_cases"` // A list of test cases per task.
}

// CreateCompassTestCasesTaskGroup is one task's test cases within a batch create request.
type CreateCompassTestCasesTaskGroup struct {
	TaskID    ulid.ULID          `json:"task_id"`
	TestCases []*CompassTestCase `json:"test_cases"`
}

type CompassTestCasesResponse struct {
	TestCases []*CompassTestCase `json:"test_cases"`
	Tasks     []*CompassTask     `json:"tasks"`
}

type TestCase struct {
	Name     string `json:"name"`
	TestCase string `json:"testCase"`
}

type CompassTestCase struct {
	ID         ulid.ULID `json:"id,omitempty"`
	Name       string    `json:"name"`
	Input      string    `json:"input,omitempty"`
	Output     string    `json:"output,omitempty"`
	TaskID     ulid.ULID `json:"task_id,omitempty"`
	InputType  string    `json:"input_type,omitempty"`
	OutputType string    `json:"output_type,omitempty"`
}

type GenerateTestCasesResponse struct {
	TestCases []TestCase `json:"test_cases"`
	Pane      int        `json:"pane"`
}

type GenerateExperimentsRequest struct {
	Domain   string        `json:"domain"`
	Document string        `json:"document"`
	Task0    BusinessCase  `json:"task0"`
	Task1    Task          `json:"task1"`
	LLMs     AvailableLLMs `json:"llms"`
}

type AvailableLLMs []string

type Experiment struct {
	Name         string       `json:"name"`
	SystemPrompt string       `json:"systemPrompt"`
	UserPrompt   string       `json:"userPrompt"`
	LLMSelection LLMSelection `json:"llmSelection"`
}

type LLMSelection struct {
	RecommendedModel string `json:"recommendedModel"`
	Justification    string `json:"justification"`
}

type CreateCompassExperimentsRequest struct {
	ExperimentsGroups []*CreateCompassExperimentsTaskGroup `json:"experiments"`
}

type CreateCompassExperimentsTaskGroup struct {
	TaskID      ulid.ULID            `json:"task_id"`
	Experiments []*CompassExperiment `json:"experiments"`
}

type CompassExperiment struct {
	ID           ulid.ULID `json:"id,omitempty"`
	Name         string    `json:"name"`
	SystemPrompt string    `json:"system_prompt,omitempty"`
	UserPrompt   string    `json:"user_prompt,omitempty"`
	TaskID       ulid.ULID `json:"task_id,omitempty"`
}
type GenerateExperimentsResponse struct {
	Name         string       `json:"name"`
	SystemPrompt string       `json:"systemPrompt"`
	UserPrompt   string       `json:"userPrompt"`
	LLMSelection LLMSelection `json:"llmSelection"`
	Pane         int          `json:"pane"`
}

type DeleteResponse struct {
	Pane int `json:"pane"`
}

type DeleteTaskResponse struct {
	Pane int `json:"pane"`
}

type DeleteMetricResponse struct {
	Pane   int `json:"pane"`
	Metric int `json:"metric"`
}

func (d *GenerateDomainRequest) Validate() error {
	if d.Document == "" {
		return errors.New("document is required")
	}

	return nil
}

func (a *GenerateAgentPreviewRequest) Validate() error {
	if a.Document == "" {
		return errors.New("document is required")
	}

	if a.Domain == "" {
		return errors.New("domain is required")
	}

	if a.Name == "" {
		return errors.New("name is required")
	}

	if a.Description == "" {
		return errors.New("description is required")
	}

	return nil
}

// ValidateGroup validates a single task's test cases within a batch create request.
func (*CreateCompassTestCasesRequest) ValidateGroup(g *CreateCompassTestCasesTaskGroup, seen map[ulid.ULID]struct{}) error {
	if g == nil {
		return errors.New("invalid test_cases entry")
	}

	if g.TaskID.IsZero() {
		return errors.New("task_id must be set for each test_cases group")
	}

	if len(g.TestCases) == 0 {
		return errors.New("test cases must not be empty")
	}

	for _, tc := range g.TestCases {
		if tc == nil {
			return errors.New("invalid test case in batch")
		}
	}

	if _, dup := seen[g.TaskID]; dup {
		return errors.New("duplicate task_id in batch")
	}

	return nil
}
