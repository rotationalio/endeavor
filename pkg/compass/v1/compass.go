package compass

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/api/v1"
)

// Client defines the client interface for the API.
type Client interface {
	DomainExtraction(ctx context.Context, in *DomainExtractionRequest) (*DomainExtractionResponse, error)
	PreviewAgent(ctx context.Context, in *PreviewAgentRequest) (*PreviewAgentResponse, error)
	CreateTasksAndMetrics(ctx context.Context, in *CreateTasksAndMetricsRequest) (*CreateTasksAndMetricsResponse, error)
	TestCaseGeneration(ctx context.Context, in *TestCasesRequest) (*TestCasesResponse, error)
	Experimentation(ctx context.Context, in *ExperimentationRequest) (*ExperimentationResponse, error)
}

type DomainExtractionRequest struct {
	Document string `json:"document"`
}

type DomainExtractionResponse struct {
	Domain      string `json:"domain"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Document    string `json:"document"`
}

type PreviewAgentRequest struct {
	Document    string `json:"document"`
	Domain      string `json:"domain"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type PreviewAgentResponse struct {
	Objectives  string   `json:"objectives"`
	Status      string   `json:"status"`
	KPIs        []*KPI   `json:"kpis"`
	EndUsers    []string `json:"end_users"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
}

type KPI struct {
	Criteria string `json:"criteria"`
	Status   string `json:"status"`
}

type CreateTasksAndMetricsRequest struct {
	Document string   `json:"document"`
	Domain   string   `json:"domain"`
	BAO      *api.BAO `json:"bao"`
}

type CreateTasksAndMetricsResponse struct {
	Tasks []*api.Task `json:"tasks"`
}

type TestCasesRequest struct {
	Domain   string      `json:"domain"`
	Document string      `json:"document"`
	BAO      *api.BAO    `json:"bao"`
	Tasks    []*api.Task `json:"tasks"`
}

type TestCasesResponse struct {
	TestCases []*api.TestCase `json:"test_cases"`
}

type ExperimentationRequest struct {
	Domain    string          `json:"domain"`
	Document  string          `json:"document"`
	BAO       *api.BAO        `json:"bao"`
	Tasks     []*api.Task     `json:"tasks"`
	TestCases []*api.TestCase `json:"test_cases"`
}

type ExperimentationResponse struct {
	Experiments []*api.Experiment `json:"experiments"`
}
