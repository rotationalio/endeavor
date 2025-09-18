package store

import (
	"context"
	"fmt"
	"io"

	"go.rtnl.ai/endeavor/pkg/store/bolt"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

// Open a key-value store with the specified URI.
func Open(databaseURL string) (s Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, err
	}

	switch uri.Scheme {
	case dsn.Bolt:
		return bolt.Open(uri)
	case dsn.Mock:
		return mock.Open(uri)
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Scheme)
	}
}

// Store is an interface to support key-value storage operations. The BeginTx method
// allows access to transaction methods.
type Store interface {
	io.Closer
	LLMStore
	DocumentStore
	AgentStore
	WorkflowStore
	TaskStore
	ExperimentStore
	RunStore
	GenerationStore
	MetricStore
	TestCaseStore
	ReviewStore
	FeedbackStore
	Begin(writeable bool) (txn.Txn, error)
}

// LLMStore is an interface for storing and retrieving models.
type LLMStore interface {
	// Create a new LLM in the store.
	CreateLLM(ctx context.Context, model *models.LLM) error

	// Get an LLM by its ID.
	GetLLM(ctx context.Context, id ulid.ULID) (*models.LLM, error)

	// ListLLMs retrieves all models in the store.
	ListLLMs(ctx context.Context, page *models.ULIDCursor) (*models.LLMPage, error)

	// Update an existing LLM in the store.
	UpdateLLM(ctx context.Context, model *models.LLM) error

	// Delete an LLM by its ID.
	DeleteLLM(ctx context.Context, id ulid.ULID) error
}

// DocumentStore is an interface for storing and retrieving documents.
type DocumentStore interface {
	// Create a new document in the store.
	CreateDocument(ctx context.Context, doc *models.Document) error

	// Get a document by its ID.
	GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error)

	// ListDocuments retrieves all documents in the store.
	ListDocuments(ctx context.Context) ([]*models.Document, error)

	// Update an existing document in the store.
	UpdateDocument(ctx context.Context, doc *models.Document) error

	// Delete a document by its ID.
	DeleteDocument(ctx context.Context, id ulid.ULID) error
}

// AgentStore is an interface for storing and retrieving agents.
type AgentStore interface {
	// Create a new agent in the store.
	CreateAgent(ctx context.Context, agent *models.Agent) error

	// Get an agent by its ID.
	GetAgent(ctx context.Context, id ulid.ULID) (*models.Agent, error)

	// Get an agent ID by its slug.
	GetAgentID(ctx context.Context, slug string) (ulid.ULID, error)

	// ListAgents retrieves all agents in the store.
	ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error)

	// Update an existing agent in the store.
	UpdateAgent(ctx context.Context, agent *models.Agent) error

	// Delete an agent by its ID.
	DeleteAgent(ctx context.Context, id ulid.ULID) error
}

// WorkflowStore is an interface for storing and retrieving workflows.
type WorkflowStore interface {
	// Create a new workflow in the store.
	CreateWorkflow(ctx context.Context, workflow *models.Workflow) error

	// Get a workflow by its ID.
	GetWorkflow(ctx context.Context, id ulid.ULID) (*models.Workflow, error)

	// ListWorkflows retrieves all workflows.
	ListWorkflows(ctx context.Context, page *models.ULIDCursor) (*models.WorkflowPage, error)

	// Update an existing workflow in the store.
	UpdateWorkflow(ctx context.Context, workflow *models.Workflow) error

	// Delete a workflow by its ID.
	DeleteWorkflow(ctx context.Context, id ulid.ULID) error
}

// TaskStore is an interface for storing and retrieving tasks.
type TaskStore interface {
	// Create a new task in the store.
	CreateTask(ctx context.Context, task *models.Task) error

	// Get a task by its ID.
	GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error)

	// Get a task ID by its slug.
	GetTaskID(ctx context.Context, slug string) (ulid.ULID, error)

	// ListTasks retrieves all tasks for an agent.
	ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error)

	// Update an existing task in the store.
	UpdateTask(ctx context.Context, task *models.Task) error

	// Delete a task by its ID.
	DeleteTask(ctx context.Context, id ulid.ULID) error
}

// ExperimentStore is an interface for storing and retrieving experiments.
type ExperimentStore interface {
	// Create a new experiment in the store.
	CreateExperiment(ctx context.Context, experiment *models.Experiment) error

	// Get an experiment by its ID.
	GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error)

	// Get an experiment by its slug.
	GetExperimentID(ctx context.Context, slug string) (ulid.ULID, error)

	// ListExperiments retrieves all experiments in the store.
	ListExperiments(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error)

	// Update an existing experiment in the store.
	UpdateExperiment(ctx context.Context, experiment *models.Experiment) error

	// Delete an experiment by its ID.
	DeleteExperiment(ctx context.Context, id ulid.ULID) error
}

// RunStore is an interface for storing and retrieving runs.
type RunStore interface {
	// Create a new run in the store.
	CreateRun(ctx context.Context, run *models.Run) error

	// Get a run by its ID.
	GetRun(ctx context.Context, id ulid.ULID) (*models.Run, error)

	// ListRuns retrieves all runs for an experiment.
	ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error)

	// Update an existing run in the store.
	UpdateRun(ctx context.Context, run *models.Run) error

	// Delete a run by its ID.
	DeleteRun(ctx context.Context, id ulid.ULID) error
}

// GenerationStore is an interface for storing and retrieving generations.
type GenerationStore interface {
	// Create a new generation in the store.
	CreateGeneration(ctx context.Context, generation *models.Generation) error

	// Get a generation by its ID.
	GetGeneration(ctx context.Context, id ulid.ULID) (*models.Generation, error)

	// ListGenerations retrieves all generations for a run.
	ListGenerations(ctx context.Context, runID ulid.ULID, prevPage *models.ULIDCursor) (*models.GenerationPage, error)

	// Update an existing generation in the store.
	UpdateGeneration(ctx context.Context, generation *models.Generation) error

	// Delete a generation by its ID.
	DeleteGeneration(ctx context.Context, id ulid.ULID) error

	// Create a new review note on a generation.
	CreateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) error

	// Update an existing review note on a generation.
	UpdateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) error

	// Delete a review note on a generation.
	DeleteGenerationComment(ctx context.Context, generationID, commentID ulid.ULID) error
}

// MetricStore is an interface for storing and retrieving metrics.
type MetricStore interface {
	// Create a new metric in the store.
	CreateMetric(ctx context.Context, metric *models.Metric) error

	// Get a metric by its ID.
	GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error)

	// ListMetrics retrieves all metrics for an experiment.
	ListMetrics(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error)

	// Update an existing metric in the store.
	UpdateMetric(ctx context.Context, metric *models.Metric) error

	// Delete a metric by its ID.
	DeleteMetric(ctx context.Context, id ulid.ULID) error
}

// TestCaseStore is an interface for storing and retrieving test cases.
type TestCaseStore interface {
	// Create a new test case in the store.
	CreateTestCase(ctx context.Context, testCase *models.TestCase) error

	// Get a test case by its ID.
	GetTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error)

	// ListTestCases retrieves all test cases for a run.
	ListTestCases(ctx context.Context, runID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error)

	// Update an existing test case in the store.
	UpdateTestCase(ctx context.Context, testCase *models.TestCase) error

	// Delete a test case by its ID.
	DeleteTestCase(ctx context.Context, id ulid.ULID) error
}

// ReviewStore is an interface for storing and retrieving reviews.
type ReviewStore interface {
	// Create a new review in the store.
	CreateReview(ctx context.Context, review *models.Review) error

	// Get a review by its ID.
	GetReview(ctx context.Context, id ulid.ULID) (*models.Review, error)

	// ListReviews retrieves all reviews for an experiment.
	ListReviews(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.ReviewPage, error)

	// Update an existing review in the store.
	UpdateReview(ctx context.Context, review *models.Review) error

	// Delete a review by its ID.
	DeleteReview(ctx context.Context, id ulid.ULID) error
}

// FeedbackStore is an interface for storing and retrieving feedback.
type FeedbackStore interface {
	// Create a new feedback in the store.
	CreateFeedback(ctx context.Context, feedback *models.Feedback) error

	// Get a feedback by its ID.
	GetFeedback(ctx context.Context, id ulid.ULID) (*models.Feedback, error)

	// Get user feedback for a specific generation.
	GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (*models.Feedback, error)

	// ListFeedback retrieves all feedback for an experiment.
	ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error)

	// Update an existing feedback in the store.
	UpdateFeedback(ctx context.Context, feedback *models.Feedback) error

	// Delete a feedback by its ID.
	DeleteFeedback(ctx context.Context, id ulid.ULID) error
}

var (
	_ txn.Txn = &bolt.Transaction{}
)
