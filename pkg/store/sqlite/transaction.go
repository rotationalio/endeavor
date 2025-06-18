package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/rotationalio/endeavor/pkg/pagination"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Transaction implements the store.Tx interface with a SQLite backend so that multiple
// database operations can be performed in a single transaction.
type Transaction struct {
	tx *sql.Tx
}

// Start a new Transaction with the given context and options.
func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (transaction *Transaction, err error) {
	// Ensure the options respect the read-only option specified by the user.
	if opts == nil {
		opts = &sql.TxOptions{ReadOnly: s.readonly}
	} else if s.readonly && !opts.ReadOnly {
		return nil, errors.ErrReadOnly
	}

	// Create a transaction with the specified context.
	var tx *sql.Tx
	if tx, err = s.conn.BeginTx(ctx, opts); err != nil {
		return nil, err
	}

	return &Transaction{tx: tx}, nil
}

func (t *Transaction) Exec(query string, args ...any) (sql.Result, error) {
	return t.tx.Exec(query, args...)
}

// Commit the transaction.
func (t *Transaction) Commit() error {
	return t.tx.Commit()
}

// Rollback the transaction.
func (t *Transaction) Rollback() error {
	return t.tx.Rollback()
}

func (t *Transaction) Close() error {
	t.tx = nil
	return nil
}

//============================================================================
// Model methods
//============================================================================

func (t *Transaction) ListModels(ctx context.Context, prevPage *models.ULIDCursor) (out *models.ModelPage, err error) {
	return listModels(t.tx, prevPage)
}

func (t *Transaction) GetModel(ctx context.Context, id ulid.ULID) (*models.Model, error) {
	return getModel(t.tx, id)
}

func (t *Transaction) CreateModel(ctx context.Context, model *models.Model) error {
	if !model.ID.IsZero() {
		return errors.ErrIDOnCreate
	}

	model.ID = ulid.Make()
	model.Created = time.Now()
	model.Modified = model.Created
	return createModel(t.tx, model)
}

func (t *Transaction) UpdateModel(ctx context.Context, model *models.Model) error {
	model.Modified = time.Now()
	return updateModel(t.tx, model)
}

func (t *Transaction) DeleteModel(ctx context.Context, id ulid.ULID) error {
	return deleteModel(t.tx, id)
}

//============================================================================
// Experiment methods
//============================================================================

func (t *Transaction) ListExperiments(ctx context.Context) (experiments []*models.Experiment, err error) {
	return listExperiments(t.tx)
}

func (t *Transaction) GetExperiment(ctx context.Context, id ulid.ULID) (out *models.Experiment, err error) {
	if out, err = getExperiment(t.tx, id); err != nil {
		return nil, err
	}

	// Retrieve associated tasks for this experiment
	var tasks []*models.Task
	if tasks, err = t.ListTasks(ctx, id); err != nil {
		return nil, err
	}
	out.SetTasks(tasks)

	return out, nil
}

func (t *Transaction) CreateExperiment(ctx context.Context, experiment *models.Experiment) (err error) {
	if !experiment.ID.IsZero() {
		return errors.ErrIDOnCreate
	}

	experiment.ID = ulid.Make()
	experiment.Created = time.Now()
	experiment.Modified = experiment.Created

	if err = createExperiment(t.tx, experiment); err != nil {
		return err
	}

	// Create the tasks associated with this experiment
	var tasks []*models.Task
	if tasks, err = experiment.Tasks(); err != nil {
		return err
	}

	for _, task := range tasks {
		task.SetExperiment(experiment)
		if err = t.CreateTask(ctx, task); err != nil {
			return err
		}
	}

	// TOOD: Create the runs associated with this experiment

	return nil
}

func (t *Transaction) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return updateExperiment(t.tx, experiment)
}

func (t *Transaction) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	return deleteExperiment(t.tx, id)
}

//============================================================================
// Task methods
//============================================================================

func (t *Transaction) ListTasks(ctx context.Context, experimentID ulid.ULID) ([]*models.Task, error) {
	return listTasks(t.tx, experimentID)
}

func (t *Transaction) GetTask(ctx context.Context, id ulid.ULID) (out *models.Task, err error) {
	if out, err = getTask(t.tx, id); err != nil {
		return nil, err
	}

	// Retrieve all associated prompt templates for this task
	var page *models.PromptTemplatePage
	if page, err = t.ListPromptTemplates(ctx, id, nil); err != nil {
		return nil, err
	}
	out.SetPromptTemplates(page.PromptTemplates)

	// Retrieve associated metrics for this task
	if err = t.ListMetrics(ctx, out); err != nil {
		return nil, err
	}

	// Retrieve associated test cases for this task
	var testCases *models.TestCasePage
	if testCases, err = t.ListTestCases(ctx, id, nil); err != nil {
		return nil, err
	}
	out.SetTestCases(testCases.TestCases)

	return out, nil
}

func (t *Transaction) CreateTask(ctx context.Context, task *models.Task) (err error) {
	if !task.ID.IsZero() {
		return errors.ErrIDOnCreate
	}

	task.ID = ulid.Make()
	task.Created = time.Now()
	task.Modified = task.Created

	if err = createTask(t.tx, task); err != nil {
		return err
	}

	// Create the prompt templates associated with this task
	var promptTemplates []*models.PromptTemplate
	if promptTemplates, err = task.PromptTemplates(); err != nil {
		return err
	}

	for _, promptTemplate := range promptTemplates {
		promptTemplate.SetTask(task)
		if err = t.CreatePromptTemplate(ctx, promptTemplate); err != nil {
			return err
		}
	}
	task.SetPromptTemplates(promptTemplates)

	// Create the metrics associated with this task/
	var metrics []*models.Metric
	if metrics, err = task.Metrics(); err != nil {
		return err
	}

	for _, metric := range metrics {
		metric.SetTask(task)
		if err = t.CreateMetric(ctx, metric); err != nil {
			return err
		}
	}
	task.SetMetrics(metrics)

	// Create the test cases associated with this task
	var testCases []*models.TestCase
	if testCases, err = task.TestCases(); err != nil {
		return err
	}

	for _, testCase := range testCases {
		testCase.SetTask(task)
		if err = t.CreateTestCase(ctx, testCase); err != nil {
			return err
		}
	}
	task.SetTestCases(testCases)

	return nil
}

func (t *Transaction) UpdateTask(ctx context.Context, task *models.Task) error {
	task.Modified = time.Now()
	return updateTask(t.tx, task)
}

func (t *Transaction) DeleteTask(ctx context.Context, id ulid.ULID) error {
	return deleteTask(t.tx, id)
}

//============================================================================
// Task methods
//============================================================================

func (t *Transaction) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	return listTestCases(t.tx, taskID, page)
}

func (t *Transaction) GetTestCase(ctx context.Context, id ulid.ULID) (out *models.TestCase, err error) {
	if out, err = getTestCase(t.tx, id); err != nil {
		return nil, err
	}

	return out, nil
}

func (t *Transaction) CreateTestCase(ctx context.Context, testCase *models.TestCase) (err error) {
	if !testCase.ID.IsZero() {
		return errors.ErrIDOnCreate
	}

	testCase.ID = ulid.Make()
	testCase.Created = time.Now()
	testCase.Modified = testCase.Created

	return createTestCase(t.tx, testCase)
}

func (t *Transaction) UpdateTestCase(ctx context.Context, testCase *models.TestCase) error {
	testCase.Modified = time.Now()
	return updateTestCase(t.tx, testCase)
}

func (t *Transaction) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	return deleteTestCase(t.tx, id)
}

//============================================================================
// Prompt template methods
//============================================================================

func (t *Transaction) ListPromptTemplates(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.PromptTemplatePage, error) {
	return listPromptTemplates(t.tx, taskID, page)
}

func (t *Transaction) GetMultiplePromptTemplates(ctx context.Context, ids []ulid.ULID) (out []*models.PromptTemplate, err error) {
	return getMultiplePromptTemplates(t.tx, ids)
}

func (t *Transaction) GetPromptTemplate(ctx context.Context, id ulid.ULID) (out *models.PromptTemplate, err error) {
	return getPromptTemplate(t.tx, id)
}

func (t *Transaction) CreatePromptTemplate(ctx context.Context, template *models.PromptTemplate) (err error) {
	if !template.ID.IsZero() {
		return errors.ErrIDOnCreate
	}

	template.ID = ulid.Make()
	template.Created = time.Now()
	template.Modified = template.Created

	if err = createPromptTemplate(t.tx, template); err != nil {
		return err
	}

	return nil
}

func (t *Transaction) UpdatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	template.Modified = time.Now()
	return updatePromptTemplate(t.tx, template)
}

func (t *Transaction) DeletePromptTemplate(ctx context.Context, id ulid.ULID) error {
	return deletePromptTemplate(t.tx, id)
}

//============================================================================
// Metric methods
//============================================================================

func (t *Transaction) ListMetrics(ctx context.Context, task *models.Task) (err error) {
	return listMetrics(t.tx, task)
}

func (t *Transaction) GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	return getMetric(t.tx, id)
}

func (t *Transaction) CreateMetric(ctx context.Context, metric *models.Metric) error {
	metric.ID = ulid.Make()
	metric.Created = time.Now()
	metric.Modified = metric.Created
	return createMetric(t.tx, metric)
}

func (t *Transaction) UpdateMetric(ctx context.Context, metric *models.Metric) error {
	metric.Modified = time.Now()
	return updateMetric(t.tx, metric)
}

func (t *Transaction) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	return deleteMetric(t.tx, id)
}

//============================================================================
// Run methods
//============================================================================

func (t *Transaction) ListRuns(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (*models.RunPage, error) {
	return listRuns(t.tx, taskID, prevPage)
}

func (t *Transaction) GetRun(ctx context.Context, id ulid.ULID) (out *models.Run, err error) {
	if out, err = getRun(t.tx, id); err != nil {
		return nil, err
	}

	// Retrieve associated model results for this run
	results := make([]*models.ModelResult, 0)
	for {
		var page *models.ModelResultPage
		if page, err = t.ListModelResults(ctx, out.ID, ulid.ULID{}, models.NewULIDCursor(ulid.ULID{}, ulid.ULID{}, pagination.MaxPageSize)); err != nil {
			return nil, err
		}
		results = append(results, page.ModelResults...)
		if page.PrevPage == nil {
			break
		}
	}
	out.SetResults(results)

	return out, nil
}

func (t *Transaction) GetRunArtifacts(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) (llms []*models.Model, templates []*models.PromptTemplate, testCases []*models.TestCase, err error) {
	if llms, err = t.GetMultipleModels(ctx, modelIDs); err != nil {
		return nil, nil, nil, err
	}

	if templates, err = t.GetMultiplePromptTemplates(ctx, promptTemplateIDs); err != nil {
		return nil, nil, nil, err
	}

	// Retrieve all test cases for the task
	// TODO: Can we do this without loading all test cases into memory?
	testCases = make([]*models.TestCase, 0)
	cursor := models.NewULIDCursor(ulid.ULID{}, ulid.ULID{}, pagination.MaxPageSize)
	for {
		var page *models.TestCasePage
		if page, err = t.ListTestCases(ctx, taskID, cursor); err != nil {
			return nil, nil, nil, err
		}
		testCases = append(testCases, page.TestCases...)
		if page.PrevPage == nil {
			break
		}
		cursor = page.PrevPage
	}

	return llms, templates, testCases, nil
}

func (t *Transaction) CreateRun(ctx context.Context, run *models.Run) (err error) {
	if !run.ID.IsZero() {
		return errors.ErrIDOnCreate
	}
	run.ID = ulid.Make()
	run.Created = time.Now()
	run.Modified = run.Created

	if err := createRun(t.tx, run); err != nil {
		return err
	}

	// Create the model results associated with this run
	var modelResults []*models.ModelResult
	if modelResults, err = run.Results(); err != nil {
		return err
	}

	for _, result := range modelResults {
		result.SetRun(run)
		if err = t.CreateModelResult(ctx, result); err != nil {
			return err
		}
	}

	return nil
}

func (t *Transaction) UpdateRun(ctx context.Context, run *models.Run) error {
	run.Modified = time.Now()
	return updateRun(t.tx, run)
}

func (t *Transaction) DeleteRun(ctx context.Context, id ulid.ULID) error {
	return deleteRun(t.tx, id)
}

// ============================================================================
// Model Result methods
// ============================================================================

func (t *Transaction) ListModelResults(ctx context.Context, runID, classID ulid.ULID, page *models.ULIDCursor) (*models.ModelResultPage, error) {
	return listModelResults(t.tx, runID, classID, page)
}

func (t *Transaction) ListRunningModelResults(ctx context.Context) ([]*models.ModelResult, error) {
	return listRunningModelResults(t.tx)
}

func (t *Transaction) GetModelResult(ctx context.Context, id ulid.ULID) (*models.ModelResult, error) {
	return getModelResult(t.tx, id)
}

func (t *Transaction) CreateModelResult(ctx context.Context, result *models.ModelResult) error {
	if !result.ID.IsZero() {
		return errors.ErrIDOnCreate
	}

	result.ID = ulid.Make()
	result.Created = time.Now()
	result.Modified = result.Created
	return createModelResult(t.tx, result)
}

func (t *Transaction) UpdateModelResult(ctx context.Context, result *models.ModelResult) error {
	result.Modified = time.Now()
	return updateModelResult(t.tx, result)
}

func (t *Transaction) DeleteModelResult(ctx context.Context, id ulid.ULID) error {
	return deleteModelResult(t.tx, id)
}

//=============================================================================
// Model methods
//=============================================================================

func (t *Transaction) GetMultipleModels(ctx context.Context, ids []ulid.ULID) ([]*models.Model, error) {
	return getMultipleModels(t.tx, ids)
}

// ============================================================================
// Task Template methods
// ============================================================================

func (t *Transaction) ListTaskTemplates(ctx context.Context, page *models.ULIDCursor) (*models.TaskTemplatePage, error) {
	return listTaskTemplates(t.tx, page)
}

func (t *Transaction) GetTaskTemplate(ctx context.Context, id ulid.ULID) (*models.TaskTemplate, error) {
	return getTaskTemplate(t.tx, id)
}

func (t *Transaction) CreateTaskTemplate(ctx context.Context, template *models.TaskTemplate) error {
	if !template.ID.IsZero() {
		return errors.ErrIDOnCreate
	}

	template.ID = ulid.Make()
	template.Created = time.Now()
	template.Modified = template.Created

	return createTaskTemplate(t.tx, template)
}
