package compass

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/ulid"
)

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

type TasksAndMetrics struct {
	Tasks []*api.Task `json:"tasks"`
}

type CompassTasksAndMetricsResponse struct {
	Tasks []*api.Task `json:"tasks"`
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
	TaskID    ulid.ULID       `json:"task_id"`
	TestCases []*api.TestCase `json:"test_cases"`
}

// ExperimentFormTestCase carries values for experiment HTMX hidden fields only (not public API JSON).
type ExperimentFormTestCase struct {
	Name     string
	TestCase string // JSON text of input context for the Compass experimentation request
}

type CompassTestCasesResponse struct {
	TestCases []*api.TestCase `json:"test_cases"`
	Tasks     []*api.Task     `json:"tasks"`
}

type TestCase struct {
	Name     string `json:"name"`
	TestCase string `json:"testCase"`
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
	TaskID      ulid.ULID         `json:"task_id"`
	Experiments []*api.Experiment `json:"experiments"`
}
type GenerateExperimentsResponse struct {
	Name         string       `json:"name"`
	SystemPrompt string       `json:"systemPrompt"`
	UserPrompt   string       `json:"userPrompt"`
	LLMSelection LLMSelection `json:"llmSelection"`
	Pane         int          `json:"-"`
}

// Validate checks test case generation output after JSON decode from Compass.
func (r *GenerateTestCasesResponse) Validate() error {
	if r == nil {
		return errors.New("test case generation response is nil")
	}

	if len(r.TestCases) == 0 {
		return errors.New("test_cases must not be empty")
	}

	for i, tc := range r.TestCases {
		if strings.TrimSpace(tc.Name) == "" {
			return fmt.Errorf("test_cases[%d].name is required", i)
		}

		if strings.TrimSpace(tc.TestCase) == "" {
			return fmt.Errorf("test_cases[%d].testCase is required", i)
		}
	}

	return nil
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
