package api

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Client defines the client interface for the API.
type Client interface {
	// Status
	Status(context.Context) (*StatusReply, error)

	// Providers
	GetProviderLLM(context.Context, *LLMSearchQuery) (*LLM, error)

	// LLMs
	ListLLMs(context.Context, *LLMListQuery) (*LLMList, error)
	GetLLM(context.Context, ulid.ULID) (*LLM, error)
	CreateLLM(context.Context, *LLM) (*LLM, error)
	UpdateLLM(context.Context, *LLM) (*LLM, error)
	DeleteLLM(context.Context, ulid.ULID) error

	// Agents
	ListAgents(context.Context, *AgentListQuery) (*AgentList, error)
	GetAgent(context.Context, ulid.ULID) (*Agent, error)
	CreateAgent(context.Context, *Agent) (*Agent, error)
	UpdateAgent(context.Context, *Agent) (*Agent, error)
	DeleteAgent(context.Context, ulid.ULID) error

	// Experiments
	ListExperiments(context.Context) (*ExperimentList, error)
	GetExperiment(context.Context, ulid.ULID) (*Experiment, error)
	CreateExperiment(context.Context, *Experiment) (*Experiment, error)
	UpdateExperiment(context.Context, *Experiment) (*Experiment, error)
	DeleteExperiment(context.Context, ulid.ULID) error

	// Tasks
	ListTasks(context.Context, ulid.ULID) (*TaskList, error)
	GetTask(context.Context, ulid.ULID) (*Task, error)
	CreateTask(context.Context, ulid.ULID, *Task) (*Task, error)
	UpdateTask(context.Context, *Task) (*Task, error)
	DeleteTask(context.Context, ulid.ULID) error

	// Test Cases
	ListTestCases(context.Context, ulid.ULID, *TestCaseListQuery) (*TestCaseList, error)
	GetTestCase(context.Context, ulid.ULID) (*TestCase, error)
	CreateTestCase(context.Context, ulid.ULID, *TestCase) (*TestCase, error)
	UpdateTestCase(context.Context, *TestCase) (*TestCase, error)
	DeleteTestCase(context.Context, ulid.ULID) error
	DownloadTestCases(context.Context, ulid.ULID, string, string) error
	UploadTestCases(context.Context, ulid.ULID, string) ([]*TestCase, error)

	// Runs
	ListRuns(context.Context, ulid.ULID, *RunListQuery) (*RunList, error)
	GetRun(context.Context, ulid.ULID) (*Run, error)
	CreateRun(context.Context, ulid.ULID, *CreateRunRequest) (*Run, error)
	UpdateRun(context.Context, *Run) (*Run, error)
	DeleteRun(context.Context, ulid.ULID) error

	// Metrics
	ListMetrics(context.Context, ulid.ULID, *MetricListQuery) (*MetricList, error)
	GetMetric(context.Context, ulid.ULID) (*Metric, error)
	CreateMetric(context.Context, ulid.ULID, *Metric) (*Metric, error)
	UpdateMetric(context.Context, *Metric) (*Metric, error)
	DeleteMetric(context.Context, ulid.ULID) error

	// Generations
	ListGenerations(context.Context, ulid.ULID, *GenerationListQuery) (*GenerationList, error)

	// Reviews
	ListReviews(context.Context, *ReviewListQuery) (*ReviewList, error)
	CreateReview(context.Context, *Review) (*Review, error)
	GetReview(context.Context, ulid.ULID) (*Review, error)
	UpdateReview(context.Context, *Review) (*Review, error)
	DeleteReview(context.Context, ulid.ULID) error

	// Feedback
	ListFeedback(context.Context, *FeedbackListQuery) (*FeedbackList, error)
	CreateFeedback(context.Context, *Feedback) (*Feedback, error)
	GetFeedback(context.Context, ulid.ULID) (*Feedback, error)
	UpdateFeedback(context.Context, *Feedback) (*Feedback, error)
	DeleteFeedback(context.Context, ulid.ULID) error

	// Users
	ListUsers(context.Context, *UserListQuery) (*UserList, error)
	CreateUser(context.Context, *User) (*User, error)
	GetUser(context.Context, ulid.ULID) (*User, error)
	UpdateUser(context.Context, *User) (*User, error)
	DeleteUser(context.Context, ulid.ULID) error

	// LLM Tools
	ListLLMTools(context.Context, *LLMToolListQuery) (*LLMToolList, error)
	CreateLLMTool(context.Context, *LLMTool) (*LLMTool, error)
	GetLLMTool(context.Context, ulid.ULID) (*LLMTool, error)
	UpdateLLMTool(context.Context, *LLMTool) (*LLMTool, error)
	DeleteLLMTool(context.Context, ulid.ULID) error

	// MCP Server
	ListMCPServers(context.Context, *MCPServerListQuery) (*MCPServerList, error)
	CreateMCPServer(context.Context, *MCPServer) (*MCPServer, error)
	GetMCPServer(context.Context, ulid.ULID) (*MCPServer, error)
	UpdateMCPServer(context.Context, *MCPServer) (*MCPServer, error)
	DeleteMCPServer(context.Context, ulid.ULID) error
}

// Reply contains standard fields for generic API replies.
type Reply struct {
	Success     bool        `json:"success"`
	Error       string      `json:"error,omitempty"`
	ErrorDetail ErrorDetail `json:"error_detail,omitempty"`
}

// Returned on status requests.
type StatusReply struct {
	Status  string `json:"status"`
	Uptime  string `json:"uptime,omitempty"`
	Version string `json:"version,omitempty"`
}

// PageQuery is used for paginated queries.
type PageQuery struct {
	PageSize      int    `json:"page_size,omitempty" url:"page_size,omitempty" form:"page_size"`
	NextPageToken string `json:"next_page_token,omitempty" url:"next_page_token,omitempty" form:"next_page_token"`
}

type Page struct {
	PrevPageToken string `json:"prev_page_token,omitempty"`
	NextPageToken string `json:"next_page_token,omitempty"`
	PageSize      int    `json:"page_size,omitempty"`
}

func NewPage(page models.Page, pageSize int) (out *Page, err error) {
	out = &Page{
		PageSize: pageSize,
	}

	if page.PrevPage != nil {
		if out.PrevPageToken, err = page.PrevPage.Token(); err != nil {
			return nil, err
		}
	}

	if page.NextPage != nil {
		if out.NextPageToken, err = page.NextPage.Token(); err != nil {
			return nil, err
		}
	}

	return out, nil
}

func (q *PageQuery) Cursor() (cursor *models.ULIDCursor, err error) {
	if q.NextPageToken != "" {
		return models.ParseULIDCursor(q.NextPageToken)
	}

	return models.NewULIDCursor(ulid.Null, ulid.Null, uint32(q.PageSize)), nil
}
