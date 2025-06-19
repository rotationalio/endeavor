package store

import (
	"context"
	"database/sql"
	"fmt"
	"io"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/mock"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sqlite"
	"go.rtnl.ai/ulid"
)

// Open a directory storage provider with the specified URI. Database URLs should either
// specify protocol+transport://user:pass@host/dbname?opt1=a&opt2=b for servers or
// protocol:///relative/path/to/file for embedded databases (for absolute paths, specify
// protocol:////absolute/path/to/file).
func Open(databaseURL string) (s Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, err
	}

	// TODO: Implement a real database store here like Postgres or SQLite.
	switch uri.Scheme {
	case dsn.Mock:
		return mock.Open(uri)
	case dsn.SQLite, dsn.SQLite3:
		return sqlite.Open(uri)
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Scheme)
	}
}

// Store is a generic storage interface allowing multiple storage backends such as
// SQLite or Postgres to be used based on the preference of the user.
type Store interface {
	io.Closer
	ModelStore
	ExperimentStore
	TaskStore
	TestCaseStore
	PromptTemplateStore
	MetricStore
	RunStore
	ModelResultStore
	TaskTemplateStore
}

// All Store implementations must implement the Store interface
var (
	_ Store = &mock.Store{}
	_ Store = &sqlite.Store{}
)

// ModelStore is an interface for storing and retrieving models.
type ModelStore interface {
	// Create a new model in the store.
	CreateModel(ctx context.Context, model *models.Model) error

	// Get a model by its ID.
	GetModel(ctx context.Context, id ulid.ULID) (*models.Model, error)

	// List all models in the store.
	ListModels(ctx context.Context, prevPage *models.ULIDCursor) (*models.ModelPage, error)

	// Update an existing model in the store.
	UpdateModel(ctx context.Context, model *models.Model) error

	// Delete a model by its ID.
	DeleteModel(ctx context.Context, id ulid.ULID) error
}

// ExperimentStore is an interface for storing and retrieving experiments.
type ExperimentStore interface {
	// Create a new experiment in the store.
	CreateExperiment(ctx context.Context, experiment *models.Experiment) error

	// Get an experiment by its ID.
	GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error)

	// List all experiments in the store.
	ListExperiments(ctx context.Context) ([]*models.Experiment, error)

	// Update an existing experiment in the store.
	UpdateExperiment(ctx context.Context, experiment *models.Experiment) error

	// Delete an experiment by its ID.
	DeleteExperiment(ctx context.Context, id ulid.ULID) error
}

// TaskStore is an interface for storing and retrieving tasks.
type TaskStore interface {
	// Create a new task in the store.
	CreateTask(ctx context.Context, task *models.Task) error

	// Get a task by its ID.
	GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error)

	// List all tasks in the store.
	ListTasks(ctx context.Context, experimentID ulid.ULID) ([]*models.Task, error)

	// Update an existing task in the store.
	UpdateTask(ctx context.Context, task *models.Task) error

	// Delete a task by its ID.
	DeleteTask(ctx context.Context, id ulid.ULID) error
}

// TestCaseStore is an interface for storing and retrieving test cases.
type TestCaseStore interface {
	// Create a new test case in the store.
	CreateTestCase(ctx context.Context, testCase *models.TestCase) error

	// Get a test case by its ID.
	GetTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error)

	// List all test cases for a task.
	ListTestCases(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (*models.TestCasePage, error)

	// Update an existing test case in the store.
	UpdateTestCase(ctx context.Context, testCase *models.TestCase) error

	// Delete a test case by its ID.
	DeleteTestCase(ctx context.Context, id ulid.ULID) error
}

// PromptTemplateStore is an interface for storing and retrieving prompt templates.
type PromptTemplateStore interface {
	// Create a new prompt template in the store.
	CreatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error

	// Get a prompt template by its ID.
	GetPromptTemplate(ctx context.Context, id ulid.ULID) (*models.PromptTemplate, error)

	// List all prompt templates in the store.
	ListPromptTemplates(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (*models.PromptTemplatePage, error)

	// Update an existing prompt template in the store.
	UpdatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error

	// Delete a prompt template by its ID.
	DeletePromptTemplate(ctx context.Context, id ulid.ULID) error
}

// MetricStore is an interface for storing and retrieving metrics.
type MetricStore interface {
	// Create a new metric in the store.
	CreateMetric(ctx context.Context, metric *models.Metric) error

	// Get a metric by its ID.
	GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error)

	// List all metrics in the store.
	ListMetrics(ctx context.Context, task *models.Task) error

	// Update an existing metric in the store.
	UpdateMetric(ctx context.Context, metric *models.Metric) error

	// Delete a metric by its ID.
	DeleteMetric(ctx context.Context, id ulid.ULID) error
}

// RunStore is an interface for storing and retrieving runs of tasks.
type RunStore interface {
	// Create a new run in the store.
	CreateRun(ctx context.Context, run *models.Run) error

	// Get a run by its ID.
	GetRun(ctx context.Context, id ulid.ULID) (*models.Run, error)

	// Get required artifacts for a run
	GetRunArtifacts(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error)

	// List all runs for a task.
	ListRuns(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (*models.RunPage, error)

	// List all active runs.
	ListActiveRuns(ctx context.Context) ([]*models.Run, error)

	// Update an existing run in the store.
	UpdateRun(ctx context.Context, run *models.Run) error

	// Delete a run by its ID.
	DeleteRun(ctx context.Context, id ulid.ULID) error
}

// ModelResult is an interface for storing outputs from models.
type ModelResultStore interface {
	// Create a new model result in the store.
	CreateModelResult(ctx context.Context, result *models.ModelResult) error

	// Get a model result by its ID.
	GetModelResult(ctx context.Context, id ulid.ULID) (*models.ModelResult, error)

	// List all model results for a run and class ID.
	ListModelResults(ctx context.Context, runID ulid.ULID, classID ulid.ULID, prevPage *models.ULIDCursor) (*models.ModelResultPage, error)

	// List all running model results.
	ListRunningModelResults(ctx context.Context) ([]*models.ModelResult, error)

	// Update an existing model result in the store.
	UpdateModelResult(ctx context.Context, result *models.ModelResult) error

	// Delete a model result by its ID.
	DeleteModelResult(ctx context.Context, id ulid.ULID) error
}

type TaskTemplateStore interface {
	// List task templates.
	ListTaskTemplates(ctx context.Context, prevPage *models.ULIDCursor) (*models.TaskTemplatePage, error)

	// Retrieve a task template by its ID.
	GetTaskTemplate(ctx context.Context, id ulid.ULID) (*models.TaskTemplate, error)

	// Create a new task template in the store.
	CreateTaskTemplate(ctx context.Context, template *models.TaskTemplate) error
}

// Tx is a transaction interface which allows for multiple operations to be performed
// inside of a reversible transaction.
type Tx interface {
	Store
	Exec(query string, args ...any) (sql.Result, error)
	Commit() error
	Rollback() error
}

// All Transaction implementations must implement the Tx interface
var (
	_ Tx = &sqlite.Transaction{}
)
