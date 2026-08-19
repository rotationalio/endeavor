package compass

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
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
	Metrics         []Metric `json:"metrics"`
}

type Metric struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Scoring     string `json:"scoring"`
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
	Domain          string                             `json:"domain"`
	Document        string                             `json:"document"`
	Task0           BusinessCase                       `json:"task0"`
	TestCasesGroups []*CreateCompassTestCasesTaskGroup `json:"test_cases"` // A list of test cases per task.
}

// CreateCompassTestCasesTaskGroup is one task's test cases within a batch create request.
type CreateCompassTestCasesTaskGroup struct {
	TaskID    ulid.ULID   `json:"task_id"`
	TestCases []*TestCase `json:"test_cases"`
}

type CompassTestCasesResponse struct {
	TestCases []*api.TestCase `json:"test_cases"`
	Tasks     []*api.Task     `json:"tasks"`
}

type TestCase struct {
	Name     string `json:"name"`
	Modality string `json:"modality,omitempty"`
	TestCase string `json:"testCase"`
}

type GenerateTestCasesResponse struct {
	TestCases []TestCase `json:"test_cases"`
	Pane      int        `json:"pane"`
}

// GenerateImageRequest is the context for the Compass image-generation task.
type GenerateImageRequest struct {
	Domain   string       `json:"domain"`
	Document string       `json:"document"`
	Task0    BusinessCase `json:"task0"`
	Task1    Task         `json:"task1"`
	Name     string       `json:"name"`
	Prompt   string       `json:"prompt"`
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
	Name           string       `json:"name"`
	InputType      string       `json:"inputType"`
	InputModality  string       `json:"inputModality"`
	OutputType     string       `json:"outputType"`
	OutputModality string       `json:"outputModality"`
	SystemPrompt   string       `json:"systemPrompt"`
	UserPrompt     string       `json:"userPrompt"`
	LLMSelection   LLMSelection `json:"llmSelection"`
}

type ModelListOptionsRequest struct {
	api.ModelListQuery
	Pane             int    `json:"pane" form:"pane"`
	RecommendedModel string `json:"recommended_model" form:"recommended_model"`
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

func (tc *TestCase) IsImage() bool {
	return strings.EqualFold(strings.TrimSpace(tc.Modality), "image")
}

// HorizonContext maps the image-generation request onto the Compass task's
// prompt template variables (domain, document, task0, task1, name, prompt).
func (in *GenerateImageRequest) HorizonContext() (map[string]any, error) {
	if in == nil {
		return nil, errors.New("image generation request is required")
	}

	data, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}

	var ctx map[string]any
	if err = json.Unmarshal(data, &ctx); err != nil {
		return nil, err
	}
	return ctx, nil
}

func (tc *TestCase) Validate() error {
	if tc.Name == "" {
		return errors.New("name is required")
	}

	if tc.TestCase == "" {
		return errors.New("test case is required")
	}

	return nil
}

// Convert a compass test case into a test case form.
// TODO: Compass should be returning this, but for now a type conversion is used.
func (tc *TestCase) TestCaseForm() *api.TestCaseForm {
	if tc == nil {
		return nil
	}

	form := &api.TestCaseForm{
		Title:         tc.Name,
		InputModality: modality.Text,
	}
	if tc.IsImage() {
		form.InputModality = modality.Text | modality.Image
	}

	// Infer if this is a JSON object or a plain text string.
	form.Context = tc.TestCase
	if json.Valid([]byte(tc.TestCase)) {
		form.ContextType = media.ApplicationJSON
	} else {
		form.ContextType = media.TextPlain
	}

	return form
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

		if err := tc.Validate(); err != nil {
			return err
		}
	}

	if _, dup := seen[g.TaskID]; dup {
		return errors.New("duplicate task_id in batch")
	}

	return nil
}
