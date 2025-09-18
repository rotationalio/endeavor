package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Transaction struct {
	s *Store
}

func (t *Transaction) Commit() error {
	return nil
}

func (t *Transaction) Rollback() error {
	return nil
}

func (t *Transaction) Close() error {
	return nil
}

func (t *Transaction) CreateLLM(ctx context.Context, model *models.LLM) error {
	return t.s.CreateLLM(ctx, model)
}

func (t *Transaction) GetLLM(ctx context.Context, id ulid.ULID) (*models.LLM, error) {
	return t.s.GetLLM(ctx, id)
}

func (t *Transaction) ListLLMs(ctx context.Context, page *models.ULIDCursor) (*models.LLMPage, error) {
	return t.s.ListLLMs(ctx, page)
}

func (t *Transaction) UpdateLLM(ctx context.Context, model *models.LLM) error {
	return t.s.UpdateLLM(ctx, model)
}

func (t *Transaction) DeleteLLM(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteLLM(ctx, id)
}

func (t *Transaction) CreateDocument(ctx context.Context, doc *models.Document) error {
	return t.s.CreateDocument(ctx, doc)
}

func (t *Transaction) GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error) {
	return t.s.GetDocument(ctx, id)
}

func (t *Transaction) ListDocuments(ctx context.Context) ([]*models.Document, error) {
	return t.s.ListDocuments(ctx)
}

func (t *Transaction) UpdateDocument(ctx context.Context, doc *models.Document) error {
	return t.s.UpdateDocument(ctx, doc)
}

func (t *Transaction) DeleteDocument(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteDocument(ctx, id)
}

func (t *Transaction) CreateAgent(ctx context.Context, agent *models.Agent) error {
	return t.s.CreateAgent(ctx, agent)
}

func (t *Transaction) GetAgent(ctx context.Context, id ulid.ULID) (*models.Agent, error) {
	return t.s.GetAgent(ctx, id)
}

func (t *Transaction) ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error) {
	return t.s.ListAgents(ctx, page)
}

func (t *Transaction) UpdateAgent(ctx context.Context, agent *models.Agent) error {
	return t.s.UpdateAgent(ctx, agent)
}

func (t *Transaction) DeleteAgent(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteAgent(ctx, id)
}

func (t *Transaction) CreateWorkflow(ctx context.Context, workflow *models.Workflow) error {
	return t.s.CreateWorkflow(ctx, workflow)
}

func (t *Transaction) GetWorkflow(ctx context.Context, id ulid.ULID) (*models.Workflow, error) {
	return t.s.GetWorkflow(ctx, id)
}

func (t *Transaction) ListWorkflows(ctx context.Context, page *models.ULIDCursor) (*models.WorkflowPage, error) {
	return t.s.ListWorkflows(ctx, page)
}

func (t *Transaction) UpdateWorkflow(ctx context.Context, workflow *models.Workflow) error {
	return t.s.UpdateWorkflow(ctx, workflow)
}

func (t *Transaction) DeleteWorkflow(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteWorkflow(ctx, id)
}

func (t *Transaction) CreateTask(ctx context.Context, task *models.Task) error {
	return t.s.CreateTask(ctx, task)
}

func (t *Transaction) GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error) {
	return t.s.GetTask(ctx, id)
}

func (t *Transaction) ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	return t.s.ListTasks(ctx, agentID, page)
}

func (t *Transaction) UpdateTask(ctx context.Context, task *models.Task) error {
	return t.s.UpdateTask(ctx, task)
}

func (t *Transaction) DeleteTask(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteTask(ctx, id)
}

func (t *Transaction) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return t.s.CreateExperiment(ctx, experiment)
}

func (t *Transaction) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	return t.s.GetExperiment(ctx, id)
}

func (t *Transaction) ListExperiments(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	return t.s.ListExperiments(ctx, agentID, page)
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

func (t *Transaction) CreateGeneration(ctx context.Context, generation *models.Generation) error {
	return t.s.CreateGeneration(ctx, generation)
}

func (t *Transaction) GetGeneration(ctx context.Context, id ulid.ULID) (*models.Generation, error) {
	return t.s.GetGeneration(ctx, id)
}

func (t *Transaction) ListGenerations(ctx context.Context, runID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error) {
	return t.s.ListGenerations(ctx, runID, page)
}

func (t *Transaction) UpdateGeneration(ctx context.Context, generation *models.Generation) error {
	return t.s.UpdateGeneration(ctx, generation)
}

func (t *Transaction) DeleteGeneration(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteGeneration(ctx, id)
}

func (t *Transaction) CreateGenerationComment(id ulid.ULID, comment *models.Comment) error {
	return nil
}

func (t *Transaction) UpdateGenerationComment(id ulid.ULID, comment *models.Comment) error {
	return nil
}

func (t *Transaction) DeleteGenerationComment(generationID, commentID ulid.ULID) error {
	return nil
}

func (t *Transaction) CreateMetric(ctx context.Context, metric *models.Metric) error {
	return t.s.CreateMetric(ctx, metric)
}

func (t *Transaction) GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	return t.s.GetMetric(ctx, id)
}

func (t *Transaction) ListMetrics(ctx context.Context, runID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	return t.s.ListMetrics(ctx, runID, page)
}

func (t *Transaction) UpdateMetric(ctx context.Context, metric *models.Metric) error {
	return t.s.UpdateMetric(ctx, metric)
}

func (t *Transaction) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteMetric(ctx, id)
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

func (t *Transaction) CreateReview(review *models.Review) error {
	return t.s.CreateReview(context.Background(), review)
}

func (t *Transaction) GetReview(id ulid.ULID) (*models.Review, error) {
	return t.s.GetReview(context.Background(), id)
}

func (t *Transaction) ListReviews(experimentID ulid.ULID, page *models.ULIDCursor) (*models.ReviewPage, error) {
	return t.s.ListReviews(context.Background(), experimentID, page)
}

func (t *Transaction) UpdateReview(review *models.Review) error {
	return t.s.UpdateReview(context.Background(), review)
}

func (t *Transaction) DeleteReview(id ulid.ULID) error {
	return t.s.DeleteReview(context.Background(), id)
}

func (t *Transaction) CreateFeedback(feedback *models.Feedback) error {
	return t.s.CreateFeedback(context.Background(), feedback)
}

func (t *Transaction) GetFeedback(id ulid.ULID) (*models.Feedback, error) {
	return t.s.GetFeedback(context.Background(), id)
}

func (t *Transaction) GenerationFeedback(generationID, userID ulid.ULID) (*models.Feedback, error) {
	return t.s.GenerationFeedback(context.Background(), generationID, userID)
}

func (t *Transaction) ListFeedback(generationID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	return t.s.ListFeedback(context.Background(), generationID, page)
}

func (t *Transaction) UpdateFeedback(feedback *models.Feedback) error {
	return t.s.UpdateFeedback(context.Background(), feedback)
}

func (t *Transaction) DeleteFeedback(id ulid.ULID) error {
	return t.s.DeleteFeedback(context.Background(), id)
}
