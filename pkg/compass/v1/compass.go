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
	GenerateExperimentation(ctx context.Context, in *GenerateExperimentationRequest) (*GenerateExperimentationResponse, error)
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
	KPIs        []*KPI   `json:"kpis"`
	EndUsers    []string `json:"end_users"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
}

type KPI struct {
	Criteria string `json:"criteria"`
	Status   string `json:"status"`
}

type GenerateTasksAndMetricsRequest struct {
	Document string   `json:"document"`
	Domain   string   `json:"domain"`
	BAO      *api.BAO `json:"bao"`
}

type GenerateTasksAndMetricsResponse struct {
	Tasks []*api.Task `json:"tasks"`
}

type GenerateTestCasesRequest struct {
	Domain   string      `json:"domain"`
	Document string      `json:"document"`
	BAO      *api.BAO    `json:"bao"`
	Tasks    []*api.Task `json:"tasks"`
}

type GenerateTestCasesResponse struct {
	TestCases []*api.TestCase `json:"test_cases"`
}

type GenerateExperimentationRequest struct {
	Domain    string          `json:"domain"`
	Document  string          `json:"document"`
	BAO       *api.BAO        `json:"bao"`
	Tasks     []*api.Task     `json:"tasks"`
	TestCases []*api.TestCase `json:"test_cases"`
}

type GenerateExperimentationResponse struct {
	Experiments []*api.Experiment `json:"experiments"`
}
