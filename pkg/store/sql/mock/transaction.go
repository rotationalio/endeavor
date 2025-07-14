package mock

import (
	"context"
	"database/sql"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Transaction struct {
	s *Store
}

func (t *Transaction) Commit() error {
	return nil
}

func (t *Transaction) Exec(query string, args ...any) (sql.Result, error) {
	return nil, nil
}

func (t *Transaction) Rollback() error {
	return nil
}

func (t *Transaction) Close() error {
	return nil
}

func (t *Transaction) CreateModel(ctx context.Context, model *models.Model) error {
	return t.s.CreateModel(ctx, model)
}

func (t *Transaction) GetModel(ctx context.Context, id ulid.ULID) (*models.Model, error) {
	return t.s.GetModel(ctx, id)
}

func (t *Transaction) ListModels(ctx context.Context, page *models.ULIDCursor) (*models.ModelPage, error) {
	return t.s.ListModels(ctx, page)
}

func (t *Transaction) UpdateModel(ctx context.Context, model *models.Model) error {
	return t.s.UpdateModel(ctx, model)
}

func (t *Transaction) DeleteModel(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteModel(ctx, id)
}

func (t *Transaction) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return t.s.CreateExperiment(ctx, experiment)
}

func (t *Transaction) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	return t.s.GetExperiment(ctx, id)
}

func (t *Transaction) ListExperiments(ctx context.Context) ([]*models.Experiment, error) {
	return t.s.ListExperiments(ctx)
}

func (t *Transaction) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return t.s.UpdateExperiment(ctx, experiment)
}

func (t *Transaction) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteExperiment(ctx, id)
}

func (t *Transaction) CreateRun(ctx context.Context, run *models.Run) error {
	return t.s.CreateRun(ctx, run)
}

func (t *Transaction) GetRun(ctx context.Context, id ulid.ULID) (*models.Run, error) {
	return t.s.GetRun(ctx, id)
}

func (t *Transaction) ListRuns(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return t.s.ListRuns(ctx, id, page)
}

func (t *Transaction) UpdateRun(ctx context.Context, run *models.Run) error {
	return t.s.UpdateRun(ctx, run)
}

func (t *Transaction) DeleteRun(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteRun(ctx, id)
}

func (t *Transaction) CreateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return t.s.CreateTestCase(ctx, testCase)
}

func (t *Transaction) GetTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error) {
	return t.s.GetTestCase(ctx, id)
}

func (t *Transaction) ListTestCases(ctx context.Context, runID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	return t.s.ListTestCases(ctx, runID, page)
}

func (t *Transaction) UpdateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return t.s.UpdateTestCase(ctx, testCase)
}

func (t *Transaction) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteTestCase(ctx, id)
}

func (t *Transaction) CreateModelResult(ctx context.Context, result *models.ModelResult) error {
	return t.s.CreateModelResult(ctx, result)
}

func (t *Transaction) GetModelResult(ctx context.Context, id ulid.ULID) (*models.ModelResult, error) {
	return t.s.GetModelResult(ctx, id)
}

func (t *Transaction) ListModelResults(ctx context.Context, runID, classID ulid.ULID, page *models.ULIDCursor) (*models.ModelResultPage, error) {
	return t.s.ListModelResults(ctx, runID, classID, page)
}

func (t *Transaction) UpdateModelResult(ctx context.Context, result *models.ModelResult) error {
	return t.s.UpdateModelResult(ctx, result)
}

func (t *Transaction) DeleteModelResult(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteModelResult(ctx, id)
}

func (t *Transaction) CreateTask(ctx context.Context, task *models.Task) error {
	return t.s.CreateTask(ctx, task)
}

func (t *Transaction) GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error) {
	return t.s.GetTask(ctx, id)
}

func (t *Transaction) ListTasks(ctx context.Context, id ulid.ULID) ([]*models.Task, error) {
	return t.s.ListTasks(ctx, id)
}

func (t *Transaction) UpdateTask(ctx context.Context, task *models.Task) error {
	return t.s.UpdateTask(ctx, task)
}

func (t *Transaction) DeleteTask(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteTask(ctx, id)
}

func (t *Transaction) CreateMetric(ctx context.Context, metric *models.Metric) error {
	return t.s.CreateMetric(ctx, metric)
}

func (t *Transaction) GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	return t.s.GetMetric(ctx, id)
}

func (t *Transaction) ListMetrics(ctx context.Context, task *models.Task) error {
	return t.s.ListMetrics(ctx, task)
}

func (t *Transaction) UpdateMetric(ctx context.Context, metric *models.Metric) error {
	return t.s.UpdateMetric(ctx, metric)
}

func (t *Transaction) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteMetric(ctx, id)
}

func (t *Transaction) CreatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	return t.s.CreatePromptTemplate(ctx, template)
}

func (t *Transaction) GetPromptTemplate(ctx context.Context, id ulid.ULID) (*models.PromptTemplate, error) {
	return t.s.GetPromptTemplate(ctx, id)
}

func (t *Transaction) ListPromptTemplates(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.PromptTemplatePage, error) {
	return t.s.ListPromptTemplates(ctx, taskID, page)
}

func (t *Transaction) UpdatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	return t.s.UpdatePromptTemplate(ctx, template)
}

func (t *Transaction) DeletePromptTemplate(ctx context.Context, id ulid.ULID) error {
	return t.s.DeletePromptTemplate(ctx, id)
}

func (t *Transaction) CreateTaskTemplate(ctx context.Context, template *models.TaskTemplate) error {
	return t.s.CreateTaskTemplate(ctx, template)
}

func (t *Transaction) GetTaskTemplate(ctx context.Context, id ulid.ULID) (*models.TaskTemplate, error) {
	return t.s.GetTaskTemplate(ctx, id)
}

func (t *Transaction) ListTaskTemplates(ctx context.Context, page *models.ULIDCursor) (*models.TaskTemplatePage, error) {
	return t.s.ListTaskTemplates(ctx, page)
}

func (t *Transaction) GetRunArtifacts(ctx context.Context, taskID ulid.ULID, modelIDs, promptTemplateIDs []ulid.ULID) (llms []*models.Model, templates []*models.PromptTemplate, testCases []*models.TestCase, err error) {
	return t.s.GetRunArtifacts(ctx, taskID, modelIDs, promptTemplateIDs)
}

func (t *Transaction) ListActiveRuns(ctx context.Context) ([]*models.Run, error) {
	return t.s.ListActiveRuns(ctx)
}

func (t *Transaction) ListRunningModelResults(ctx context.Context) ([]*models.ModelResult, error) {
	return t.s.ListRunningModelResults(ctx)
}
