package compass

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/api/v1"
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

type TestCase struct {
	Name     string `json:"name"`
	TestCase string `json:"testCase"`
}

type GenerateTestCasesResponse struct {
	TestCases []TestCase `json:"test_cases"`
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
