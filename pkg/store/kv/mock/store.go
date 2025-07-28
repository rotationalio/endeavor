package mock

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Store implements an in-memory key-value store for testing purposes.
type Store struct {
	documents map[ulid.ULID]*models.Document
	agents    map[ulid.ULID]*models.Agent
	workflows map[ulid.ULID]*models.Workflow
}

func Open(uri *dsn.DSN) (*Store, error) {
	store := &Store{
		documents: make(map[ulid.ULID]*models.Document),
	}
	return store, nil
}

func (s *Store) Begin(writeable bool) (txn.Txn, error) {
	return &Transaction{
		s: s,
	}, nil
}

func (s *Store) Close() error {
	return nil
}

func (s *Store) Reset() {
	s.documents = make(map[ulid.ULID]*models.Document)
}

func (s *Store) SetDocumentFixture(doc *models.Document) {
	if doc.ID.IsZero() {
		doc.ID = ulid.Make()
	}
	s.documents[doc.ID] = doc
}

func (s *Store) CreateDocument(ctx context.Context, doc *models.Document) error {
	doc.ID = ulid.Make()
	s.documents[doc.ID] = doc
	return nil
}

func (s *Store) GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error) {
	if doc, exists := s.documents[id]; exists {
		return doc, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) ListDocuments(ctx context.Context) ([]*models.Document, error) {
	docs := make([]*models.Document, 0, len(s.documents))
	for _, doc := range s.documents {
		docs = append(docs, doc)
	}
	return docs, nil
}

func (s *Store) UpdateDocument(ctx context.Context, doc *models.Document) error {
	if _, exists := s.documents[doc.ID]; !exists {
		return errors.ErrNotFound
	}
	s.documents[doc.ID] = doc
	return nil
}

func (s *Store) DeleteDocument(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.documents[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.documents, id)
	return nil
}

func (s *Store) CreateAgent(ctx context.Context, agent *models.Agent) error {
	agent.ID = ulid.Make()
	s.agents[agent.ID] = agent
	return nil
}

func (s *Store) GetAgent(ctx context.Context, id ulid.ULID) (*models.Agent, error) {
	if agent, exists := s.agents[id]; exists {
		return agent, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error) {
	agents := make([]*models.Agent, 0, len(s.agents))
	for _, agent := range s.agents {
		agents = append(agents, agent)
	}
	return &models.AgentPage{
		Agents: agents,
	}, nil
}

func (s *Store) UpdateAgent(ctx context.Context, agent *models.Agent) error {
	if _, exists := s.agents[agent.ID]; !exists {
		return errors.ErrNotFound
	}
	s.agents[agent.ID] = agent
	return nil
}

func (s *Store) DeleteAgent(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.agents[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.agents, id)
	return nil
}

func (s *Store) CreateWorkflow(ctx context.Context, workflow *models.Workflow) error {
	workflow.ID = ulid.Make()
	s.workflows[workflow.ID] = workflow
	return nil
}

func (s *Store) GetWorkflow(ctx context.Context, id ulid.ULID) (*models.Workflow, error) {
	if workflow, exists := s.workflows[id]; exists {
		return workflow, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) ListWorkflows(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.WorkflowPage, error) {
	workflows := make([]*models.Workflow, 0)
	for _, workflow := range s.workflows {
		workflows = append(workflows, workflow)
	}
	return &models.WorkflowPage{
		Workflows: workflows,
	}, nil
}

func (s *Store) UpdateWorkflow(ctx context.Context, workflow *models.Workflow) error {
	if _, exists := s.workflows[workflow.ID]; !exists {
		return errors.ErrNotFound
	}
	s.workflows[workflow.ID] = workflow
	return nil
}

func (s *Store) DeleteWorkflow(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.workflows[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.workflows, id)
	return nil
}

func (s *Store) CreateTask(ctx context.Context, task *models.Task) error {
	return nil
}

func (s *Store) GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error) {
	return nil, nil
}

func (s *Store) ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error) {
	return nil, nil
}

func (s *Store) UpdateTask(ctx context.Context, task *models.Task) error {
	return nil
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	return nil, nil
}

func (s *Store) ListExperiments(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error) {
	return nil, nil
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return nil
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateMetric(ctx context.Context, metric *models.Metric) error {
	return nil
}

func (s *Store) GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	return nil, nil
}

func (s *Store) ListMetrics(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error) {
	return nil, nil
}

func (s *Store) UpdateMetric(ctx context.Context, metric *models.Metric) error {
	return nil
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	return nil
}

func (s *Store) GetPromptTemplate(ctx context.Context, id ulid.ULID) (*models.PromptTemplate, error) {
	return nil, nil
}

func (s *Store) ListPromptTemplates(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.PromptTemplatePage, error) {
	return nil, nil
}

func (s *Store) UpdatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	return nil
}

func (s *Store) DeletePromptTemplate(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateGeneration(ctx context.Context, generation *models.Generation) error {
	return nil
}

func (s *Store) GetGeneration(ctx context.Context, id ulid.ULID) (*models.Generation, error) {
	return nil, nil
}

func (s *Store) ListGenerations(ctx context.Context, runID ulid.ULID, prevPage *models.ULIDCursor) (*models.GenerationPage, error) {
	return nil, nil
}

func (s *Store) UpdateGeneration(ctx context.Context, generation *models.Generation) error {
	return nil
}

func (s *Store) DeleteGeneration(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateModel(ctx context.Context, model *models.LLM) error {
	return nil
}

func (s *Store) GetModel(ctx context.Context, id ulid.ULID) (*models.LLM, error) {
	return nil, nil
}

func (s *Store) ListModels(ctx context.Context, page *models.ULIDCursor) (*models.ModelPage, error) {
	return nil, nil
}

func (s *Store) UpdateModel(ctx context.Context, model *models.LLM) error {
	return nil
}

func (s *Store) DeleteModel(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateRun(ctx context.Context, run *models.Run) error {
	return nil
}

func (s *Store) GetRun(ctx context.Context, id ulid.ULID) (*models.Run, error) {
	return nil, nil
}

func (s *Store) ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error) {
	return nil, nil
}

func (s *Store) UpdateRun(ctx context.Context, run *models.Run) error {
	return nil
}

func (s *Store) DeleteRun(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return nil
}

func (s *Store) GetTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error) {
	return nil, nil
}

func (s *Store) ListTestCases(ctx context.Context, runID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	return nil, nil
}

func (s *Store) UpdateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return nil
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	return nil
}
