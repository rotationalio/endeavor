package sqlite

import (
	"context"
	"database/sql"
	"time"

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
	if err = t.ListTasks(ctx, out); err != nil {
		return nil, err
	}

	// TODO: List runs for this experiment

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

func (t *Transaction) ListTasks(ctx context.Context, experiment *models.Experiment) (err error) {
	return listTasks(t.tx, experiment)
}

func (t *Transaction) GetTask(ctx context.Context, id ulid.ULID) (out *models.Task, err error) {
	if out, err = getTask(t.tx, id); err != nil {
		return nil, err
	}

	// Retrieve associated prompt templates for this task
	if err = t.ListPromptTemplates(ctx, out); err != nil {
		return nil, err
	}

	// Retrieve associated metrics for this task
	if err = t.ListMetrics(ctx, out); err != nil {
		return nil, err
	}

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

	// TODO: Create the test cases associated with this task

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

func (t *Transaction) ListPromptTemplates(ctx context.Context, task *models.Task) (err error) {
	return listPromptTemplates(t.tx, task)
}

func (t *Transaction) GetPromptTemplate(ctx context.Context, id ulid.ULID) (out *models.PromptTemplate, err error) {
	if out, err = getPromptTemplate(t.tx, id); err != nil {
		return nil, err
	}

	// Retrieve associated messages for this prompt template
	if err = t.ListMessageTemplates(ctx, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (t *Transaction) CreatePromptTemplate(ctx context.Context, template *models.PromptTemplate) (err error) {
	template.ID = ulid.Make()
	template.Created = time.Now()
	template.Modified = template.Created

	if err = createPromptTemplate(t.tx, template); err != nil {
		return err
	}

	// Create the messages associated with this prompt template
	var messages []*models.MessageTemplate
	if messages, err = template.Messages(); err != nil {
		return err
	}

	for _, message := range messages {
		message.SetPromptTemplate(template)
		if err = t.CreateMessageTemplate(ctx, message); err != nil {
			return err
		}
	}
	template.SetMessages(messages)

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
// Message template methods
//============================================================================

func (t *Transaction) ListMessageTemplates(ctx context.Context, promptTemplate *models.PromptTemplate) (err error) {
	return listMessageTemplates(t.tx, promptTemplate)
}

func (t *Transaction) CreateMessageTemplate(ctx context.Context, message *models.MessageTemplate) error {
	message.ID = ulid.Make()
	message.Created = time.Now()
	message.Modified = message.Created
	return createMessageTemplate(t.tx, message)
}

func (t *Transaction) GetMessageTemplate(ctx context.Context, id ulid.ULID) (*models.MessageTemplate, error) {
	return getMessageTemplate(t.tx, id)
}

func (t *Transaction) UpdateMessageTemplate(ctx context.Context, message *models.MessageTemplate) error {
	message.Modified = time.Now()
	return updateMessageTemplate(t.tx, message)
}

func (t *Transaction) DeleteMessageTemplate(ctx context.Context, id ulid.ULID) error {
	return deleteMessageTemplate(t.tx, id)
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
