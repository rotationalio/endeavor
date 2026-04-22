package compass

import (
	"context"
	"errors"

	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/ulid"
)

// Client defines the client interface for the API.
type Client interface {
	GenerateDomain(ctx context.Context, in *GenerateDomainRequest) (*GenerateDomainResponse, error)
	GenerateAgentPreview(ctx context.Context, in *GenerateAgentPreviewRequest) (*GenerateAgentPreviewResponse, error)
	GenerateTasksAndMetrics(ctx context.Context, in *GenerateTasksAndMetricsRequest) (*GenerateTasksAndMetricsResponse, error)
	GenerateTestCases(ctx context.Context, in *GenerateTestCasesRequest) (*GenerateTestCasesResponse, error)
	GenerateExperimentation(ctx context.Context, in *GenerateExperimentRequest) (*Experiment, error)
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
	Domain      string   `json:"domain"`
	Document    string   `json:"document"`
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
	Tasks    []Task       `json:"tasks"`
	Domain   string       `json:"domain"`
	Document string       `json:"document"`
	Task0    BusinessCase `json:"task0"`
}

type TasksAndMetrics struct {
	Tasks    []*api.Task  `json:"tasks"`
	Document string       `json:"document"`
	Domain   string       `json:"domain"`
	Task0    BusinessCase `json:"task0"`
}

type CompassTasksAndMetricsResponse struct {
	Domain   string       `json:"domain"`
	Document string       `json:"document"`
	Task0    BusinessCase `json:"task0"`
	Tasks    []*api.Task  `json:"tasks"`
}

type GenerateTestCasesRequest struct {
	Domain   string       `json:"domain"`
	Document string       `json:"document"`
	Task0    BusinessCase `json:"task0"`
	Task1    Task         `json:"task1"`
}

// CreateCompassTestCasesRequest is the JSON body for POST /v1/compass/testcases/batch
// (HTMX + form-json from the Compass test cases step).
//
// Top-level fields carry shared Compass context into the next workflow step
// ([CompassTestCasesResponse] / experiment generation). Task1 must be populated;
// it is required for experimentation after test cases are saved.
//
// The "test_cases" array is a list of per-task groups (not a flat list of cases).
// Each group has a ULID "task_id" (JSON string) and a nested "test_cases" array of
// [api.TestCase] objects. The HTTP handler rejects an empty top-level "test_cases"
// array; [CreateCompassTestCasesRequest.ValidateGroup] checks each group and duplicate
// task_id against a caller-maintained seen set (the handler records each accepted id).
type CreateCompassTestCasesRequest struct {
	Document        string                             `json:"document"`
	Domain          string                             `json:"domain"`
	Task0           BusinessCase                       `json:"task0"`
	Task1           Task                               `json:"task1"`
	TestCasesGroups []*CreateCompassTestCasesTaskGroup `json:"test_cases"`
}

// CreateCompassTestCasesTaskGroup is one task's test cases within a batch create request.
type CreateCompassTestCasesTaskGroup struct {
	TaskID    ulid.ULID       `json:"task_id"`
	TestCases []*api.TestCase `json:"test_cases"`
}

type CompassTestCasesResponse struct {
	Domain   string       `json:"domain"`
	Document string       `json:"document"`
	Task0    BusinessCase `json:"task0"`
	Task1    Task         `json:"task1"`
}

type TestCase struct {
	Name     string `json:"name"`
	TestCase string `json:"testCase"`
}

type GenerateTestCasesResponse struct {
	TestCases []TestCase `json:"test_cases"`
	Pane      int        `json:"pane"`
}

type GenerateExperimentRequest struct {
	Domain   string                          `json:"domain"`
	Document string                          `json:"document"`
	Task0    BusinessCase                    `json:"task0"`
	Task1    GenerateTasksAndMetricsResponse `json:"task1"`
	Task2    GenerateTestCasesResponse       `json:"task2,omitempty"`
	LLMs     AvailableLLMs                   `json:"llms"`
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

// ValidateGroup checks one per-task group: non-nil group, non-zero task_id, non-empty
// nested test_cases, no nil *api.TestCase, and task_id not already present in seen.
// The caller must set seen[g.TaskID] = struct{}{} after this returns nil.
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
