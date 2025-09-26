package bolt

import (
	"context"
	"encoding/json"

	bolt "go.etcd.io/bbolt"
	dberr "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/namespace"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/endeavor/pkg/utils"
	"go.rtnl.ai/ulid"
)

// Transaction implements the store.Tx interface with a Bolt backend so that multiple
// database operations can be performed in a single transaction.
type Transaction struct {
	tx        *bolt.Tx
	writeable bool
}

func (s *Store) Begin(writeable bool) (txn.Txn, error) {
	return s.BeginTx(writeable)
}

// Start a new Transaction
func (s *Store) BeginTx(writeable bool) (*Transaction, error) {
	tx, err := s.db.Begin(writeable)
	if err != nil {
		return nil, err
	}
	return &Transaction{tx: tx, writeable: writeable}, nil
}

// Commit the transaction
func (t *Transaction) Commit() error {
	// In bolt, only read-write transactions can be committed. Read-only transactions
	// should be rolled back.
	if t.writeable {
		return t.tx.Commit()
	} else {
		return t.tx.Rollback()
	}
}

// Rollback the transaction
func (t *Transaction) Rollback() error {
	return t.tx.Rollback()
}

// Close the transaction
func (t *Transaction) Close() error {
	t.tx = nil
	return nil
}

//============================================================================
// LLM methods
//============================================================================

func (t *Transaction) ListLLMs(ctx context.Context, page *models.ULIDCursor) (out *models.LLMPage, err error) {
	return listLLMs(t.tx, page)
}

func (t *Transaction) CreateLLM(ctx context.Context, model *models.LLM) error {
	model.Create()
	return createLLM(t.tx, model)
}

func (t *Transaction) GetLLM(ctx context.Context, id ulid.ULID) (*models.LLM, error) {
	return getLLM(t.tx, id)
}

func (t *Transaction) UpdateLLM(ctx context.Context, in *models.LLM) (err error) {
	// Ensure that the LLM exists before updating
	var llm *models.LLM
	if llm, err = t.GetLLM(ctx, in.ID); err != nil {
		return err
	}

	in.Update(llm.BaseModel)
	return updateLLM(t.tx, in)
}

func (t *Transaction) DeleteLLM(ctx context.Context, id ulid.ULID) error {
	return deleteLLM(t.tx, id)
}

//============================================================================
// Document methods
//============================================================================

func (t *Transaction) ListDocuments(ctx context.Context) (out []*models.Document, err error) {
	out = make([]*models.Document, 0)

	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	bucket.ForEach(func(k, v []byte) error {
		doc := &models.Document{}
		if err = json.Unmarshal(v, doc); err != nil {
			return err
		}

		out = append(out, doc)
		return nil
	})

	return out, nil
}

func (t *Transaction) CreateDocument(ctx context.Context, in *models.Document) (err error) {
	in.Create()

	// Marshal the document into bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the document in the database
	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (t *Transaction) GetDocument(ctx context.Context, id ulid.ULID) (out *models.Document, err error) {
	out = &models.Document{}

	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the document by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the document data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (t *Transaction) UpdateDocument(ctx context.Context, in *models.Document) (err error) {
	// Ensure that the document exists before updating
	var doc *models.Document
	if doc, err = t.GetDocument(ctx, in.ID); err != nil {
		return err
	}
	in.Update(doc.BaseModel)

	// Marshal the document into bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the document in the database
	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Put(in.ID[:], data); err != nil {
		return err
	}

	return nil
}

func (t *Transaction) DeleteDocument(ctx context.Context, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	// Check if the document still exists
	if data := bucket.Get(id[:]); data != nil {
		return dberr.ErrNotFound
	}

	return nil
}

//============================================================================
// Agent methods
//============================================================================

func (t *Transaction) ListAgents(ctx context.Context, page *models.ULIDCursor) (out *models.AgentPage, err error) {
	return listAgents(t.tx, page)
}

func (t *Transaction) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	in.Create()

	// Ensure there is a slug
	if in.Slug == "" {
		in.MakeSlug()
	}

	// Ensure unique slugs
	if _, err = getAgentID(t.tx, in.Slug); err == nil {
		return dberr.ErrAlreadyExists
	}

	// Create the slug index entry
	if err = putAgentID(t.tx, in); err != nil {
		return err
	}

	return createAgent(t.tx, in)
}

func (t *Transaction) GetAgent(ctx context.Context, id ulid.ULID) (out *models.Agent, err error) {
	return getAgent(t.tx, id)
}

func (t *Transaction) GetAgentID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	return getAgentID(t.tx, slug)
}

func (t *Transaction) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	// Ensure the agent exists before updating
	var agent *models.Agent
	if agent, err = t.GetAgent(ctx, in.ID); err != nil {
		return err
	}

	// Generate the slug if we don't have one, otherwise use the provided slug
	switch {
	case in.Slug == "" && agent.Slug != "":
		in.Slug = agent.Slug
	case in.Slug == "" && agent.Slug == "":
		in.MakeSlug()
	}

	if agent.Slug != in.Slug {
		// Does the new slug already exist?
		if _, err = getAgentID(t.tx, in.Slug); err == nil {
			return dberr.ErrAlreadyExists
		}

		// Delete the old slug index entry
		if err = deleteAgentID(t.tx, agent.Slug); err != nil {
			return err
		}
	}

	// Update the slug index
	if err = putAgentID(t.tx, in); err != nil {
		return err
	}

	// Preserve ID references and timestamps
	in.TaskIDs = agent.TaskIDs
	in.Update(agent.BaseModel)
	return updateAgent(t.tx, in)
}

func (t *Transaction) DeleteAgent(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the agent exists before deleting
	var agent *models.Agent
	if agent, err = t.GetAgent(ctx, id); err != nil {
		return err
	}

	// Delete the slug index entry if it exists
	if agent.Slug != "" {
		if err = deleteAgentID(t.tx, agent.Slug); err != nil {
			return err
		}
	}

	if err = deleteAgent(t.tx, id); err != nil {
		return err
	}

	// Delete associated tasks
	for _, id := range agent.TaskIDs {
		if err = deleteTask(t.tx, id); err != nil {
			return err
		}
	}

	return nil
}

//============================================================================
// Workflow methods
//============================================================================

func (t *Transaction) ListWorkflows(ctx context.Context, page *models.ULIDCursor) (out *models.WorkflowPage, err error) {
	return listWorkflows(t.tx, page)
}

func (t *Transaction) CreateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	in.Create()
	return createWorkflow(t.tx, in)
}

func (t *Transaction) GetWorkflow(ctx context.Context, id ulid.ULID) (out *models.Workflow, err error) {
	return getWorkflow(t.tx, id)
}

func (t *Transaction) UpdateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	// Ensure that the workflow exists before updating
	var workflow *models.Workflow
	if workflow, err = t.GetWorkflow(ctx, in.ID); err != nil {
		return err
	}

	in.Update(workflow.BaseModel)
	return updateWorkflow(t.tx, in)
}

func (t *Transaction) DeleteWorkflow(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the workflow exists before deleting
	if _, err = t.GetWorkflow(ctx, id); err != nil {
		return err
	}

	return deleteWorkflow(t.tx, id)
}

//============================================================================
// Task methods
//============================================================================

func (t *Transaction) ListTasks(ctx context.Context, id ulid.ULID, cursor *models.ULIDCursor) (out *models.TaskPage, err error) {
	return listTasks(t.tx, id, cursor)
}

func (t *Transaction) CreateTask(ctx context.Context, in *models.Task) (err error) {
	in.Create()

	// Ensure there is a slug
	if in.Slug == "" {
		in.MakeSlug()
	}

	// Ensure unique slugs
	if _, err = getTaskID(t.tx, in.Slug); err == nil {
		return dberr.ErrAlreadyExists
	}

	// Create the slug index entry
	if err = putTaskID(t.tx, in); err != nil {
		return err
	}

	if err = createTask(t.tx, in); err != nil {
		return err
	}

	// Create any metrics associated with the task
	var metrics []*models.Metric
	if metrics, err = in.Metrics(); err != nil {
		return err
	}

	for _, metric := range metrics {
		metric.TaskID = in.ID
		if err = t.CreateMetric(ctx, metric); err != nil {
			return err
		}
	}

	// Create any test cases associated with the task
	var testCases []*models.TestCase
	if testCases, err = in.TestCases(); err != nil {
		return err
	}

	for _, testCase := range testCases {
		testCase.TaskID = in.ID
		if err = t.CreateTestCase(ctx, testCase); err != nil {
			return err
		}
	}

	// Add a reference to the task in the agent
	var agent *models.Agent
	if agent, err = t.GetAgent(ctx, in.AgentID); err != nil {
		return err
	}
	agent.TaskIDs = append(agent.TaskIDs, in.ID)

	return t.UpdateAgent(ctx, agent)
}

func (t *Transaction) GetTask(ctx context.Context, id ulid.ULID) (out *models.Task, err error) {
	if out, err = getTask(t.tx, id); err != nil {
		return nil, err
	}

	// Retrieve test cases for the task
	var page *models.TestCasePage
	if page, err = t.ListTestCases(ctx, id, nil); err != nil {
		return nil, err
	}
	out.SetTestCases(page.TestCases)
	return out, nil
}

func (t *Transaction) GetTaskID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	return getTaskID(t.tx, slug)
}

func (t *Transaction) UpdateTask(ctx context.Context, in *models.Task) (err error) {
	// Ensure that the task exists before updating
	var task *models.Task
	if task, err = t.GetTask(ctx, in.ID); err != nil {
		return err
	}

	// Generate the slug if we don't have one, otherwise use the provided slug
	switch {
	case in.Slug == "" && task.Slug != "":
		in.Slug = task.Slug
	case in.Slug == "" && task.Slug == "":
		in.MakeSlug()
	}

	// Ensure the slug index is updated
	if task.Slug != in.Slug {
		// Does the new slug already exist?
		if _, err = getTaskID(t.tx, in.Slug); err == nil {
			return dberr.ErrAlreadyExists
		}

		// Delete the old slug index entry
		if err = deleteTaskID(t.tx, task.Slug); err != nil {
			return err
		}
	}

	// Update the slug index
	if err = putTaskID(t.tx, in); err != nil {
		return err
	}

	// Preserve ID references and timestamps
	in.AgentID = task.AgentID
	in.ExperimentIDs = task.ExperimentIDs
	in.MetricIDs = task.MetricIDs
	in.TestCaseIDs = task.TestCaseIDs
	in.Update(task.BaseModel)
	return updateTask(t.tx, in)
}

func (t *Transaction) DeleteTask(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the task exists before deleting
	var task *models.Task
	if task, err = t.GetTask(ctx, id); err != nil {
		return err
	}

	// Delete the slug index if it exists
	if task.Slug != "" {
		if err = deleteTaskID(t.tx, task.Slug); err != nil {
			return err
		}
	}

	if err = deleteTask(t.tx, id); err != nil {
		return err
	}

	// Delete associated experiments
	for _, experimentID := range task.ExperimentIDs {
		if err = deleteExperiment(t.tx, experimentID); err != nil {
			return err
		}
	}

	// Delete associated metrics
	for _, metricID := range task.MetricIDs {
		if err = deleteMetric(t.tx, metricID); err != nil {
			return err
		}
	}

	// Delete associated test cases
	for _, testCaseID := range task.TestCaseIDs {
		if err = deleteTestCase(t.tx, testCaseID); err != nil {
			return err
		}
	}

	// Delete references from the agent
	var agent *models.Agent
	if agent, err = t.GetAgent(ctx, task.AgentID); err != nil {
		return err
	}
	agent.TaskIDs = utils.RemoveULID(agent.TaskIDs, task.ID)

	return t.UpdateAgent(ctx, agent)
}

//============================================================================
// Metric methods
//============================================================================

func (t *Transaction) CreateMetric(ctx context.Context, in *models.Metric) (err error) {
	in.Create()
	return createMetric(t.tx, in)
}

func (t *Transaction) GetMetric(ctx context.Context, id ulid.ULID) (out *models.Metric, err error) {
	return getMetric(t.tx, id)
}

func (t *Transaction) ListMetrics(ctx context.Context, id ulid.ULID, cursor *models.ULIDCursor) (out *models.MetricPage, err error) {
	return listMetrics(t.tx, id, cursor)
}

func (t *Transaction) UpdateMetric(ctx context.Context, in *models.Metric) (err error) {
	// Ensure that the metric exists before updating
	var metric *models.Metric
	if metric, err = t.GetMetric(ctx, in.ID); err != nil {
		return err
	}

	// Preserve ID references and timestamps
	in.TaskID = metric.TaskID
	in.Update(metric.BaseModel)
	return updateMetric(t.tx, in)
}

func (t *Transaction) DeleteMetric(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the metric exists before deleting
	var metric *models.Metric
	if metric, err = t.GetMetric(ctx, id); err != nil {
		return err
	}

	if err = deleteMetric(t.tx, id); err != nil {
		return err
	}

	// Delete foreign key reference from the task
	var task *models.Task
	if task, err = t.GetTask(ctx, metric.TaskID); err != nil {
		return err
	}
	task.MetricIDs = utils.RemoveULID(task.MetricIDs, metric.ID)

	if err = t.UpdateTask(ctx, task); err != nil {
		return err
	}

	return nil
}

//============================================================================
// Test case methods
//============================================================================

func (t *Transaction) CreateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	in.Create()

	if err = createTestCase(t.tx, in); err != nil {
		return err
	}

	// Create foreign key reference on the task
	var task *models.Task
	if task, err = t.GetTask(ctx, in.TaskID); err != nil {
		return err
	}
	task.TestCaseIDs = append(task.TestCaseIDs, in.ID)

	return t.UpdateTask(ctx, task)
}

func (t *Transaction) GetTestCase(ctx context.Context, id ulid.ULID) (out *models.TestCase, err error) {
	return getTestCase(t.tx, id)
}

func (t *Transaction) ListTestCases(ctx context.Context, id ulid.ULID, cursor *models.ULIDCursor) (out *models.TestCasePage, err error) {
	return listTestCases(t.tx, id, cursor)
}

func (t *Transaction) UpdateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	var testCase *models.TestCase
	if testCase, err = t.GetTestCase(ctx, in.ID); err != nil {
		return err
	}

	// Preserve ID references and timestamps
	in.TaskID = testCase.TaskID
	in.Update(testCase.BaseModel)
	return updateTestCase(t.tx, in)
}

func (t *Transaction) DeleteTestCase(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the test case exists before deleting
	var testCase *models.TestCase
	if testCase, err = t.GetTestCase(ctx, id); err != nil {
		return err
	}

	if err = deleteTestCase(t.tx, id); err != nil {
		return err
	}

	// Delete foreign key reference from the task
	var task *models.Task
	if task, err = t.GetTask(ctx, testCase.TaskID); err != nil {
		return err
	}
	task.TestCaseIDs = utils.RemoveULID(task.TestCaseIDs, testCase.ID)

	if err = t.UpdateTask(ctx, task); err != nil {
		return err
	}

	return deleteTestCase(t.tx, id)
}

//============================================================================
// Experiment methods
//============================================================================

func (t *Transaction) CreateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	in.Create()

	// Ensure there is a slug
	if in.Slug == "" {
		in.MakeSlug()
	}

	// Ensure unique slugs
	if _, err = getExperimentID(t.tx, in.Slug); err == nil {
		return dberr.ErrAlreadyExists
	}

	// Create the slug index entry
	if err = putExperimentID(t.tx, in); err != nil {
		return err
	}

	return createExperiment(t.tx, in)
}

func (t *Transaction) GetExperimentID(ctx context.Context, slug string) (id ulid.ULID, err error) {
	return getExperimentID(t.tx, slug)
}

func (t *Transaction) GetExperiment(ctx context.Context, id ulid.ULID) (out *models.Experiment, err error) {
	if out, err = getExperiment(t.tx, id); err != nil {
		return nil, err
	}

	// Get the ID of the latest run
	var runPage *models.RunPage
	if runPage, err = listRuns(t.tx, id, nil); err != nil {
		return nil, err
	}

	// Populate the experiment with generation info from the latest run
	if len(runPage.Runs) > 0 {
		runID := runPage.Runs[len(runPage.Runs)-1].ID

		var page *models.GenerationPage
		if page, err = listGenerations(t.tx, id, runID, nil); err != nil {
			return nil, err
		}

		out.SetGenerations(page.Generations)
	}

	return out, nil
}

func (t *Transaction) ListExperiments(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.ExperimentPage, err error) {
	return listExperiments(t.tx, id, page)
}

func (t *Transaction) UpdateExperiment(ctx context.Context, in *models.Experiment) (err error) {
	// Ensure that the experiment exists before updating
	var experiment *models.Experiment
	if experiment, err = t.GetExperiment(ctx, in.ID); err != nil {
		return err
	}

	// Generate the slug if we don't have one, otherwise use the provided slug
	// TODO: This logic is duplicated in other update methods so it could be refactored
	// into a shared function in the models package along with the ID and timestamp
	// handling.
	switch {
	case in.Slug == "" && experiment.Slug != "":
		in.Slug = experiment.Slug
	case in.Slug == "" && experiment.Slug == "":
		in.MakeSlug()
	}

	// Ensure the slug index is updated
	if experiment.Slug != in.Slug {
		// Does the new slug already exist?
		if _, err = getExperimentID(t.tx, in.Slug); err == nil {
			return dberr.ErrAlreadyExists
		}

		// Delete the old slug index entry
		if err = deleteExperimentID(t.tx, experiment.Slug); err != nil {
			return err
		}
	}

	// Update the slug index
	if err = putExperimentID(t.tx, in); err != nil {
		return err
	}

	// Preserve ID references and timestamps
	// TODO: this logic works with the API endpoints but does not allow us to update
	// an experiment to add runs or generations. We need to refactor this when we have
	// HonuDB since this logic is inconsistent. For now, we just update the experiment
	// with the existing TaskID, RunIDs, and GenerationIDs if they are not provided.
	// A better approach would be to have dedicated methods to add/remove runs and
	// generations from an experiment.
	if in.TaskID.IsZero() {
		in.TaskID = experiment.TaskID
	}

	if in.RunIDs == nil {
		in.RunIDs = experiment.RunIDs
	}

	if in.GenerationIDs == nil {
		in.GenerationIDs = experiment.GenerationIDs
	}

	in.Update(experiment.BaseModel)
	return updateExperiment(t.tx, in)
}

func (t *Transaction) DeleteExperiment(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the experiment exists before deleting
	var experiment *models.Experiment
	if experiment, err = t.GetExperiment(ctx, id); err != nil {
		return err
	}

	// Delete the slug index if it exists
	if experiment.Slug != "" {
		if err = deleteExperimentID(t.tx, experiment.Slug); err != nil {
			return err
		}
	}

	if err = deleteExperiment(t.tx, id); err != nil {
		return err
	}

	// Delete associated runs
	for _, runID := range experiment.RunIDs {
		if err = deleteRun(t.tx, runID); err != nil {
			return err
		}
	}

	// Delete references from the task
	var task *models.Task
	if task, err = t.GetTask(ctx, experiment.TaskID); err != nil {
		return err
	}
	task.ExperimentIDs = utils.RemoveULID(task.ExperimentIDs, experiment.ID)

	if err = t.UpdateTask(ctx, task); err != nil {
		return err
	}

	return nil
}

//============================================================================
// Run methods
//============================================================================

func (t *Transaction) CreateRun(ctx context.Context, in *models.Run) (err error) {
	in.Create()
	return createRun(t.tx, in)
}

func (t *Transaction) GetRun(ctx context.Context, id ulid.ULID) (out *models.Run, err error) {
	return getRun(t.tx, id)
}

func (t *Transaction) ListRuns(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.RunPage, err error) {
	return listRuns(t.tx, id, page)
}

func (t *Transaction) UpdateRun(ctx context.Context, in *models.Run) (err error) {
	var run *models.Run
	if run, err = t.GetRun(ctx, in.ID); err != nil {
		return err
	}

	// Preserve ID references and timestamps
	// TODO: this logic works with the API endpoints but does not allow us to update
	// an run to add test cases or generations. We need to refactor this when we have
	// HonuDB since this logic is inconsistent. For now, we just update the experiment
	// with the existing TaskID, RunIDs, and GenerationIDs if they are not provided.
	// A better approach would be to have dedicated methods to add/remove runs and
	// generations from an experiment.
	if in.ExperimentID.IsZero() {
		in.ExperimentID = run.ExperimentID
	}

	if in.GenerationIDs == nil {
		in.GenerationIDs = run.GenerationIDs
	}

	if in.TestCaseIDs == nil {
		in.TestCaseIDs = run.TestCaseIDs
	}

	in.Update(run.BaseModel)
	return updateRun(t.tx, in)
}

func (t *Transaction) DeleteRun(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the run exists before deleting
	var run *models.Run
	if run, err = t.GetRun(ctx, id); err != nil {
		return err
	}

	if err = deleteRun(t.tx, id); err != nil {
		return err
	}

	// Delete associated generations
	for _, generationID := range run.GenerationIDs {
		if err = deleteGeneration(t.tx, generationID); err != nil {
			return err
		}
	}

	// Delete foreign key reference from the experiment
	var experiment *models.Experiment
	if experiment, err = t.GetExperiment(ctx, run.ExperimentID); err != nil {
		return err
	}
	experiment.RunIDs = utils.RemoveULID(experiment.RunIDs, run.ID)

	if err = t.UpdateExperiment(ctx, experiment); err != nil {
		return err
	}

	return nil
}

//============================================================================
// Generation methods
//============================================================================

func (t *Transaction) CreateGeneration(ctx context.Context, in *models.Generation) (err error) {
	in.Create()
	return createGeneration(t.tx, in)
}

func (t *Transaction) GetGeneration(ctx context.Context, id ulid.ULID) (out *models.Generation, err error) {
	return getGeneration(t.tx, id)
}

func (t *Transaction) UpdateGeneration(ctx context.Context, in *models.Generation) (err error) {
	var generation *models.Generation
	if generation, err = t.GetGeneration(ctx, in.ID); err != nil {
		return err
	}

	// Preserve ID references and timestamps
	in.ExperimentID = generation.ExperimentID
	in.RunID = generation.RunID
	in.TestCaseID = generation.TestCaseID
	in.Update(generation.BaseModel)
	return updateGeneration(t.tx, in)
}

func (t *Transaction) DeleteGeneration(ctx context.Context, id ulid.ULID) (err error) {
	// Check if the generation exists before deleting
	var generation *models.Generation
	if generation, err = t.GetGeneration(ctx, id); err != nil {
		return err
	}

	// Delete the generation
	if err = deleteGeneration(t.tx, id); err != nil {
		return err
	}

	// Delete foreign key reference from the experiment
	var experiment *models.Experiment
	if experiment, err = t.GetExperiment(ctx, generation.ExperimentID); err != nil {
		return err
	}
	experiment.GenerationIDs = utils.RemoveULID(experiment.GenerationIDs, generation.ID)

	if err = t.UpdateExperiment(ctx, experiment); err != nil {
		return err
	}

	// Delete foreign key reference from the run
	var run *models.Run
	if run, err = t.GetRun(ctx, generation.RunID); err != nil {
		return err
	}
	run.GenerationIDs = utils.RemoveULID(run.GenerationIDs, generation.ID)

	return t.UpdateRun(ctx, run)
}

func (t *Transaction) ListGenerations(ctx context.Context, experimentID ulid.ULID, cursor *models.ULIDCursor) (out *models.GenerationPage, err error) {
	// List all generations for the given experiment ID
	var experiment *models.Experiment
	if experiment, err = t.GetExperiment(ctx, experimentID); err != nil {
		return nil, err
	}

	// If there are no runs, return an empty page
	if len(experiment.RunIDs) == 0 {
		return &models.GenerationPage{
			Generations: nil,
			Page:        models.Page{},
		}, nil
	}

	return listGenerations(t.tx, experimentID, experiment.RunIDs[0], cursor)
}
