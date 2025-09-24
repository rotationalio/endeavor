package mock

import (
	"context"
	"sort"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

// Store implements an in-memory key-value store for testing purposes.
type Store struct {
	documents     map[ulid.ULID]*models.Document
	agents        map[ulid.ULID]*models.Agent
	agentIDs      map[string]ulid.ULID
	workflows     map[ulid.ULID]*models.Workflow
	experiments   map[ulid.ULID]*models.Experiment
	experimentIDs map[string]ulid.ULID
	generations   map[ulid.ULID]*models.Generation
	llms          map[ulid.ULID]*models.LLM
	tasks         map[ulid.ULID]*models.Task
	taskIDs       map[string]ulid.ULID
	testCases     map[ulid.ULID]*models.TestCase
	runs          map[ulid.ULID]*models.Run
}

func Open(uri *dsn.DSN) (*Store, error) {
	store := &Store{
		documents:     make(map[ulid.ULID]*models.Document),
		agents:        make(map[ulid.ULID]*models.Agent),
		agentIDs:      make(map[string]ulid.ULID),
		workflows:     make(map[ulid.ULID]*models.Workflow),
		experiments:   make(map[ulid.ULID]*models.Experiment),
		experimentIDs: make(map[string]ulid.ULID),
		generations:   make(map[ulid.ULID]*models.Generation),
		llms:          make(map[ulid.ULID]*models.LLM),
		tasks:         make(map[ulid.ULID]*models.Task),
		taskIDs:       make(map[string]ulid.ULID),
		testCases:     make(map[ulid.ULID]*models.TestCase),
		runs:          make(map[ulid.ULID]*models.Run),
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
	s.agents = make(map[ulid.ULID]*models.Agent)
	s.agentIDs = make(map[string]ulid.ULID)
	s.workflows = make(map[ulid.ULID]*models.Workflow)
	s.experiments = make(map[ulid.ULID]*models.Experiment)
	s.generations = make(map[ulid.ULID]*models.Generation)
	s.llms = make(map[ulid.ULID]*models.LLM)
	s.tasks = make(map[ulid.ULID]*models.Task)
	s.testCases = make(map[ulid.ULID]*models.TestCase)
	s.runs = make(map[ulid.ULID]*models.Run)
}

//==========================================================
// Setters for tests
//==========================================================

func (s *Store) SetAgentFixture(agent *models.Agent) {
	if agent.ID.IsZero() {
		agent.ID = ulid.Make()
	}
	s.agents[agent.ID] = agent
}

func (s *Store) SetDocumentFixture(doc *models.Document) {
	if doc.ID.IsZero() {
		doc.ID = ulid.Make()
	}
	s.documents[doc.ID] = doc
}

func (s *Store) SetExperimentFixture(experiment *models.Experiment) {
	if experiment.ID.IsZero() {
		experiment.ID = ulid.Make()
	}
	s.experiments[experiment.ID] = experiment
}

func (s *Store) SetGenerationFixture(generation *models.Generation) {
	if generation.ID.IsZero() {
		generation.ID = ulid.Make()
	}
	s.generations[generation.ID] = generation
}

func (s *Store) SetLLMFixture(llm *models.LLM) {
	if llm.ID.IsZero() {
		llm.ID = ulid.Make()
	}
	s.llms[llm.ID] = llm
}

func (s *Store) SetTaskFixture(task *models.Task) {
	if task.ID.IsZero() {
		task.ID = ulid.Make()
	}
	s.tasks[task.ID] = task
}

func (s *Store) SetTestCaseFixture(testCase *models.TestCase) {
	if testCase.ID.IsZero() {
		testCase.ID = ulid.Make()
	}
	s.testCases[testCase.ID] = testCase
}

func (s *Store) SetRunFixture(run *models.Run) {
	if run.ID.IsZero() {
		run.ID = ulid.Make()
	}
	s.runs[run.ID] = run
}

//==========================================================
// Mock Store Methods
//==========================================================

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

func (s *Store) GetAgentID(ctx context.Context, slug string) (ulid.ULID, error) {
	if id, exists := s.agentIDs[slug]; exists {
		return id, nil
	}
	return ulid.Null, errors.ErrNotFound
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

func (s *Store) ListWorkflows(ctx context.Context, page *models.ULIDCursor) (*models.WorkflowPage, error) {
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
	if task.ID.IsZero() {
		task.ID = ulid.Make()
	}
	s.tasks[task.ID] = task
	return nil
}

func (s *Store) GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error) {
	if task, exists := s.tasks[id]; exists {
		return task, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) GetTaskID(ctx context.Context, slug string) (ulid.ULID, error) {
	if id, exists := s.taskIDs[slug]; exists {
		return id, nil
	}
	return ulid.Null, errors.ErrNotFound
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

func (s *Store) GetExperimentID(ctx context.Context, slug string) (ulid.ULID, error) {
	if id, exists := s.experimentIDs[slug]; exists {
		return id, nil
	}
	return ulid.Null, errors.ErrNotFound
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

func (s *Store) CreateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) error {
	return nil
}

func (s *Store) UpdateGenerationComment(ctx context.Context, generationID ulid.ULID, comment *models.Comment) error {
	return nil
}

func (s *Store) DeleteGenerationComment(ctx context.Context, generationID, commentID ulid.ULID) error {
	return nil
}

func (s *Store) CreateLLM(ctx context.Context, model *models.LLM) error {
	if model.ID.IsZero() {
		model.ID = ulid.Make()
	}
	s.llms[model.ID] = model
	return nil
}

func (s *Store) GetLLM(ctx context.Context, id ulid.ULID) (*models.LLM, error) {
	if llm, exists := s.llms[id]; exists {
		return llm, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) ListLLMs(ctx context.Context, page *models.ULIDCursor) (*models.LLMPage, error) {
	return nil, nil
}

func (s *Store) UpdateLLM(ctx context.Context, model *models.LLM) error {
	return nil
}

func (s *Store) DeleteLLM(ctx context.Context, id ulid.ULID) error {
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
	if testCase.ID.IsZero() {
		testCase.ID = ulid.Make()
	}
	s.testCases[testCase.ID] = testCase
	return nil
}

func (s *Store) GetTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error) {
	return nil, nil
}

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.TestCasePage, err error) {
	out = &models.TestCasePage{
		TestCases: make([]*models.TestCase, 0, len(s.testCases)),
	}

	for _, tc := range s.testCases {
		if tc.TaskID != taskID {
			continue
		}
		out.TestCases = append(out.TestCases, tc)
	}

	// Sort by ID for consistency
	sort.Slice(out.TestCases, func(i, j int) bool {
		return out.TestCases[i].ID.Compare(out.TestCases[j].ID) < 0
	})

	return out, nil
}

func (s *Store) UpdateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return nil
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateReview(ctx context.Context, review *models.Review) error {
	return nil
}

func (s *Store) GetReview(ctx context.Context, id ulid.ULID) (*models.Review, error) {
	return nil, nil
}

func (s *Store) ListReviews(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.ReviewPage, error) {
	return nil, nil
}

func (s *Store) UpdateReview(ctx context.Context, review *models.Review) error {
	return nil
}

func (s *Store) DeleteReview(ctx context.Context, id ulid.ULID) error {
	return nil
}

func (s *Store) CreateFeedback(ctx context.Context, feedback *models.Feedback) error {
	return nil
}

func (s *Store) GetFeedback(ctx context.Context, id ulid.ULID) (*models.Feedback, error) {
	return nil, nil
}

func (s *Store) GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (out *models.Feedback, err error) {
	return nil, nil
}

func (s *Store) ListFeedback(ctx context.Context, generationID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error) {
	return nil, nil
}

func (s *Store) UpdateFeedback(ctx context.Context, feedback *models.Feedback) error {
	return nil
}

func (s *Store) DeleteFeedback(ctx context.Context, id ulid.ULID) error {
	return nil
}
