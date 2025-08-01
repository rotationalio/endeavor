package txn

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Txn is an interface that allows multiple operations to be performed inside of a single
// transaction.
type Txn interface {
	ModelTxn
	DocumentTxn
	AgentTxn
	WorkflowTxn
	TaskTxn
	ExperimentTxn
	RunTxn
	GenerationTxn
	MetricTxn
	TestCaseTxn
	PromptTemplateTxn
	TaskTemplateTxn
	Commit() error
	Rollback() error
}

type ModelTxn interface {
	CreateModel(ctx context.Context, model *models.LLM) error
	GetModel(ctx context.Context, id ulid.ULID) (*models.LLM, error)
	ListModels(ctx context.Context, page *models.ULIDCursor) (*models.ModelPage, error)
	UpdateModel(ctx context.Context, model *models.LLM) error
	DeleteModel(ctx context.Context, id ulid.ULID) error
}

// DocumentTxn allows for multiple document operations to be performed inside of a
// single transaction.
type DocumentTxn interface {
	CreateDocument(ctx context.Context, doc *models.Document) error
	GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error)
	ListDocuments(ctx context.Context) ([]*models.Document, error)
	UpdateDocument(ctx context.Context, doc *models.Document) error
	DeleteDocument(ctx context.Context, id ulid.ULID) error
}

type AgentTxn interface {
	CreateAgent(ctx context.Context, agent *models.Agent) error
	GetAgent(ctx context.Context, id ulid.ULID) (*models.Agent, error)
	ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error)
	UpdateAgent(ctx context.Context, agent *models.Agent) error
	DeleteAgent(ctx context.Context, id ulid.ULID) error
}

type WorkflowTxn interface {
	CreateWorkflow(ctx context.Context, workflow *models.Workflow) error
	GetWorkflow(ctx context.Context, id ulid.ULID) (*models.Workflow, error)
	ListWorkflows(ctx context.Context, page *models.ULIDCursor) (*models.WorkflowPage, error)
	UpdateWorkflow(ctx context.Context, workflow *models.Workflow) error
	DeleteWorkflow(ctx context.Context, id ulid.ULID) error
}

type TaskTxn interface {
	CreateTask(ctx context.Context, task *models.Task) error
	GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error)
	ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error)
	UpdateTask(ctx context.Context, task *models.Task) error
	DeleteTask(ctx context.Context, id ulid.ULID) error
}

type ExperimentTxn interface {
	CreateExperiment(ctx context.Context, experiment *models.Experiment) error
	GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error)
	ListExperiments(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error)
	UpdateExperiment(ctx context.Context, experiment *models.Experiment) error
	DeleteExperiment(ctx context.Context, id ulid.ULID) error
}

type RunTxn interface {
	CreateRun(ctx context.Context, run *models.Run) error
	GetRun(ctx context.Context, id ulid.ULID) (*models.Run, error)
	ListRuns(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error)
	UpdateRun(ctx context.Context, run *models.Run) error
	DeleteRun(ctx context.Context, id ulid.ULID) error
}

type GenerationTxn interface {
	CreateGeneration(ctx context.Context, generation *models.Generation) error
	GetGeneration(ctx context.Context, id ulid.ULID) (*models.Generation, error)
	ListGenerations(ctx context.Context, runID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error)
	UpdateGeneration(ctx context.Context, generation *models.Generation) error
	DeleteGeneration(ctx context.Context, id ulid.ULID) error
}

type MetricTxn interface {
	CreateMetric(ctx context.Context, metric *models.Metric) error
	GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error)
	ListMetrics(ctx context.Context, runID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error)
	UpdateMetric(ctx context.Context, metric *models.Metric) error
	DeleteMetric(ctx context.Context, id ulid.ULID) error
}

type TestCaseTxn interface {
	CreateTestCase(ctx context.Context, testCase *models.TestCase) error
	GetTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error)
	ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error)
	UpdateTestCase(ctx context.Context, testCase *models.TestCase) error
	DeleteTestCase(ctx context.Context, id ulid.ULID) error
}

type PromptTemplateTxn interface {
	CreatePromptTemplate(ctx context.Context, prompt *models.PromptTemplate) error
	GetPromptTemplate(ctx context.Context, id ulid.ULID) (*models.PromptTemplate, error)
	UpdatePromptTemplate(ctx context.Context, prompt *models.PromptTemplate) error
	DeletePromptTemplate(ctx context.Context, id ulid.ULID) error
}

type TaskTemplateTxn interface {
	CreateTaskTemplate(ctx context.Context, template *models.TaskTemplate) error
	GetTaskTemplate(ctx context.Context, id ulid.ULID) (*models.TaskTemplate, error)
	ListTaskTemplates(ctx context.Context, page *models.ULIDCursor) (*models.TaskTemplatePage, error)
	UpdateTaskTemplate(ctx context.Context, template *models.TaskTemplate) error
	DeleteTaskTemplate(ctx context.Context, id ulid.ULID) error
}
