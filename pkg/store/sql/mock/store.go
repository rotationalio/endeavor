package mock

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"sync"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sql/txn"
	"go.rtnl.ai/ulid"
)

// Store implements the store.Store interface implemented as an in-memory mock
// interface for testing and development purposes.
type Store struct {
	sync.RWMutex
	models          map[ulid.ULID]*models.Model
	experiments     map[ulid.ULID]*models.Experiment
	tasks           map[ulid.ULID]*models.Task
	testCases       map[ulid.ULID]*models.TestCase
	promptTemplates map[ulid.ULID]*models.PromptTemplate
	runs            map[ulid.ULID]*models.Run
	modelResults    map[ulid.ULID]*models.ModelResult
	metrics         map[ulid.ULID]*models.Metric
	taskTemplates   map[ulid.ULID]*models.TaskTemplate

	// Mock functions for testing purposes
	OnGetRunArtifacts func(context.Context, ulid.ULID, []ulid.ULID, []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error)
}

func Open(uri *dsn.DSN) (*Store, error) {
	store := &Store{

		models:          make(map[ulid.ULID]*models.Model),
		experiments:     make(map[ulid.ULID]*models.Experiment),
		tasks:           make(map[ulid.ULID]*models.Task),
		testCases:       make(map[ulid.ULID]*models.TestCase),
		promptTemplates: make(map[ulid.ULID]*models.PromptTemplate),
		runs:            make(map[ulid.ULID]*models.Run),
		modelResults:    make(map[ulid.ULID]*models.ModelResult),
		metrics:         make(map[ulid.ULID]*models.Metric),
		taskTemplates:   make(map[ulid.ULID]*models.TaskTemplate),
	}
	return store, nil
}

func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
	return &Transaction{
		s: s,
	}, nil
}

func (s *Store) Close() error {
	return nil
}

func (s *Store) Reset() {
	s.models = make(map[ulid.ULID]*models.Model)
	s.experiments = make(map[ulid.ULID]*models.Experiment)
	s.tasks = make(map[ulid.ULID]*models.Task)
	s.testCases = make(map[ulid.ULID]*models.TestCase)
	s.promptTemplates = make(map[ulid.ULID]*models.PromptTemplate)
	s.runs = make(map[ulid.ULID]*models.Run)
	s.modelResults = make(map[ulid.ULID]*models.ModelResult)
	s.metrics = make(map[ulid.ULID]*models.Metric)
	s.taskTemplates = make(map[ulid.ULID]*models.TaskTemplate)
}

func (s *Store) SetGetRunArtifacts(fn func(context.Context, ulid.ULID, []ulid.ULID, []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error)) {
	s.OnGetRunArtifacts = fn
}

func (s *Store) SetRunFixture(run *models.Run) {
	s.runs[run.ID] = run
}

func (s *Store) SetModelFixture(model *models.Model) {
	s.models[model.ID] = model
}

func (s *Store) SetModelResultFixture(result *models.ModelResult) {
	s.modelResults[result.ID] = result
}

func (s *Store) SetExperimentFixture(experiment *models.Experiment) {
	s.experiments[experiment.ID] = experiment
}

func (s *Store) SetTaskFixture(task *models.Task) {
	s.tasks[task.ID] = task
}

func (s *Store) SetTestCaseFixture(testCase *models.TestCase) {
	s.testCases[testCase.ID] = testCase
}

func (s *Store) SetPromptTemplateFixture(promptTemplate *models.PromptTemplate) {
	s.promptTemplates[promptTemplate.ID] = promptTemplate
}

func (s *Store) SetMetricFixture(metric *models.Metric) {
	s.metrics[metric.ID] = metric
}

func (s *Store) SetTaskTemplateFixture(taskTemplate *models.TaskTemplate) {
	s.taskTemplates[taskTemplate.ID] = taskTemplate
}

func (s *Store) CreateModel(ctx context.Context, model *models.Model) error {
	s.Lock()
	defer s.Unlock()

	if model == nil {
		return nil
	}
	model.ID = ulid.Make()
	s.models[model.ID] = model
	return nil
}

func (s *Store) GetModel(ctx context.Context, id ulid.ULID) (*models.Model, error) {
	s.RLock()
	defer s.RUnlock()

	if model, exists := s.models[id]; exists {
		return model, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) ListModels(ctx context.Context, prevPage *models.ULIDCursor) (*models.ModelPage, error) {
	s.RLock()
	defer s.RUnlock()

	out := &models.ModelPage{}
	in := make(map[ulid.ULID]Sortable, len(s.models))
	for id, model := range s.models {
		in[id] = model
	}

	var generic []Sortable
	generic, out.PrevPage, out.NextPage = GetPage(in, prevPage)
	for _, item := range generic {
		if model, ok := item.(*models.Model); !ok {
			panic(fmt.Sprintf("item %v does not implement *models.Model", item))
		} else {
			out.Models = append(out.Models, model)
		}
	}
	return out, nil
}

func (s *Store) UpdateModel(ctx context.Context, model *models.Model) error {
	s.Lock()
	defer s.Unlock()

	if model == nil {
		return nil
	}
	if _, exists := s.models[model.ID]; !exists {
		return errors.ErrNotFound
	}
	s.models[model.ID] = model
	return nil
}

func (s *Store) DeleteModel(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.models[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.models, id)
	return nil
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	s.Lock()
	defer s.Unlock()

	if experiment == nil {
		return nil
	}
	experiment.ID = ulid.Make()
	s.experiments[experiment.ID] = experiment
	return nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	s.RLock()
	defer s.RUnlock()

	if experiment, exists := s.experiments[id]; exists {
		return experiment, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	s.Lock()
	defer s.Unlock()

	if experiment == nil {
		return nil
	}
	if _, exists := s.experiments[experiment.ID]; !exists {
		return errors.ErrNotFound
	}
	s.experiments[experiment.ID] = experiment
	return nil
}

func (s *Store) ListExperiments(ctx context.Context) ([]*models.Experiment, error) {
	s.RLock()
	defer s.RUnlock()

	experiments := make([]*models.Experiment, 0, len(s.experiments))
	for _, experiment := range s.experiments {
		experiments = append(experiments, experiment)
	}
	return experiments, nil
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.experiments[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.experiments, id)
	return nil
}

func (s *Store) CreateTask(ctx context.Context, task *models.Task) error {
	s.Lock()
	defer s.Unlock()

	if task == nil {
		return nil
	}

	_, exists := s.experiments[task.ExperimentID]
	if !exists {
		return errors.ErrNotFound
	}

	task.ID = ulid.Make()
	s.tasks[task.ID] = task
	return nil
}

func (s *Store) GetTask(ctx context.Context, id ulid.ULID) (*models.Task, error) {
	s.RLock()
	defer s.RUnlock()

	if task, exists := s.tasks[id]; exists {
		return task, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateTask(ctx context.Context, task *models.Task) error {
	s.Lock()
	defer s.Unlock()

	if task == nil {
		return nil
	}
	if _, exists := s.tasks[task.ID]; !exists {
		return errors.ErrNotFound
	}
	s.tasks[task.ID] = task
	return nil
}

func (s *Store) ListTasks(ctx context.Context, experimentID ulid.ULID) ([]*models.Task, error) {
	s.RLock()
	defer s.RUnlock()

	tasks := make([]*models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		if task.ExperimentID.Compare(experimentID) == 0 {
			tasks = append(tasks, task)
		}
	}

	// Sort by ID for consistent ordering
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID.Compare(tasks[j].ID) < 0
	})

	return tasks, nil
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}

func (s *Store) CreateTestCase(ctx context.Context, testCase *models.TestCase) error {
	s.Lock()
	defer s.Unlock()

	if testCase == nil {
		return nil
	}
	testCase.ID = ulid.Make()
	s.testCases[testCase.ID] = testCase
	return nil
}

func (s *Store) GetTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error) {
	s.RLock()
	defer s.RUnlock()

	if testCase, exists := s.testCases[id]; exists {
		return testCase, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateTestCase(ctx context.Context, testCase *models.TestCase) error {
	s.Lock()
	defer s.Unlock()

	if testCase == nil {
		return nil
	}
	if _, exists := s.testCases[testCase.ID]; !exists {
		return errors.ErrNotFound
	}
	s.testCases[testCase.ID] = testCase
	return nil
}

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (*models.TestCasePage, error) {
	s.RLock()
	defer s.RUnlock()

	out := &models.TestCasePage{}
	in := make(map[ulid.ULID]Sortable, len(s.models))
	for id, tc := range s.testCases {
		if tc.TaskID.Compare(taskID) == 0 {
			in[id] = tc
		}
	}

	var generic []Sortable
	generic, out.PrevPage, out.NextPage = GetPage(in, prevPage)
	for _, item := range generic {
		if tc, ok := item.(*models.TestCase); !ok {
			panic(fmt.Sprintf("item %v does not implement *models.TestCase", item))
		} else {
			out.TestCases = append(out.TestCases, tc)
		}
	}
	return out, nil
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.testCases[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.testCases, id)
	return nil
}

func (s *Store) CreatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	s.Lock()
	defer s.Unlock()

	if template == nil {
		return nil
	}
	template.ID = ulid.Make()
	s.promptTemplates[template.ID] = template
	return nil
}

func (s *Store) GetPromptTemplate(ctx context.Context, id ulid.ULID) (*models.PromptTemplate, error) {
	s.RLock()
	defer s.RUnlock()

	if template, exists := s.promptTemplates[id]; exists {
		return template, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	s.Lock()
	defer s.Unlock()

	if template == nil {
		return nil
	}
	if _, exists := s.promptTemplates[template.ID]; !exists {
		return errors.ErrNotFound
	}
	s.promptTemplates[template.ID] = template
	return nil
}

func (s *Store) ListPromptTemplates(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.PromptTemplatePage, err error) {
	s.RLock()
	defer s.RUnlock()

	out = &models.PromptTemplatePage{}
	in := make(map[ulid.ULID]Sortable, len(s.promptTemplates))
	for id, template := range s.promptTemplates {
		if template.TaskID.Compare(taskID) == 0 {
			in[id] = template
		}
	}

	var generic []Sortable
	generic, out.PrevPage, out.NextPage = GetPage(in, prevPage)
	for _, item := range generic {
		if template, ok := item.(*models.PromptTemplate); !ok {
			panic(fmt.Sprintf("item %v does not implement *models.PromptTemplate", item))
		} else {
			out.PromptTemplates = append(out.PromptTemplates, template)
		}
	}
	return out, nil
}

func (s *Store) DeletePromptTemplate(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.promptTemplates[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.promptTemplates, id)
	return nil
}

func (s *Store) CreateMetric(ctx context.Context, metric *models.Metric) error {
	s.Lock()
	defer s.Unlock()

	if metric == nil {
		return nil
	}
	metric.ID = ulid.Make()
	s.metrics[metric.ID] = metric
	return nil
}

func (s *Store) GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	s.RLock()
	defer s.RUnlock()

	if metric, exists := s.metrics[id]; exists {
		return metric, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateMetric(ctx context.Context, metric *models.Metric) error {
	s.Lock()
	defer s.Unlock()

	if metric == nil {
		return nil
	}
	if _, exists := s.metrics[metric.ID]; !exists {
		return errors.ErrNotFound
	}
	s.metrics[metric.ID] = metric
	return nil
}

func (s *Store) ListMetrics(ctx context.Context, task *models.Task) error {
	s.RLock()
	defer s.RUnlock()

	if task == nil {
		return errors.ErrNotFound
	}
	metrics := make([]*models.Metric, 0, len(s.metrics))
	for _, metric := range s.metrics {
		if metric.TaskID == task.ID {
			metrics = append(metrics, metric)
		}
	}
	task.SetMetrics(metrics)
	return nil
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.metrics[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.metrics, id)
	return nil
}

func (s *Store) CreateRun(ctx context.Context, run *models.Run) error {
	s.Lock()
	defer s.Unlock()

	if run == nil {
		return nil
	}
	run.ID = ulid.Make()

	// Create a new pointer to avoid race conditions in tests
	data := *run
	runCopy := &data
	s.runs[run.ID] = runCopy

	// Create model results for the run
	results, err := run.Results()
	if err != nil {
		return err
	}

	for _, result := range results {
		result.ID = ulid.Make()
		result.SetRun(runCopy)
		s.modelResults[result.ID] = result
	}

	return nil
}

func (s *Store) GetRun(ctx context.Context, id ulid.ULID) (*models.Run, error) {
	s.RLock()
	defer s.RUnlock()

	if run, exists := s.runs[id]; exists {
		// Create a new pointer to the run to avoid race conditions in tests
		data := *run
		runCopy := &data
		return runCopy, nil
	}

	return nil, errors.ErrNotFound
}

func (s *Store) GetRunArtifacts(ctx context.Context, taskID ulid.ULID, modelIDs []ulid.ULID, promptTemplateIDs []ulid.ULID) ([]*models.Model, []*models.PromptTemplate, []*models.TestCase, error) {
	s.RLock()
	defer s.RUnlock()

	if s.OnGetRunArtifacts != nil {
		return s.OnGetRunArtifacts(ctx, taskID, modelIDs, promptTemplateIDs)
	}

	panic("No mock implementation for GetRunArtifacts()")
}

func (s *Store) ListRuns(ctx context.Context, taskID ulid.ULID, prevPage *models.ULIDCursor) (*models.RunPage, error) {
	s.RLock()
	defer s.RUnlock()

	out := &models.RunPage{}
	in := make(map[ulid.ULID]Sortable, len(s.runs))
	for id, run := range s.runs {
		if run.TaskID.Compare(taskID) == 0 {
			in[id] = run
		}
	}
	var generic []Sortable
	generic, out.PrevPage, out.NextPage = GetPage(in, prevPage)
	for _, item := range generic {
		if run, ok := item.(*models.Run); !ok {
			panic(fmt.Sprintf("item %v does not implement *models.Run", item))
		} else {
			out.Runs = append(out.Runs, run)
		}
	}
	return out, nil
}

func (s *Store) ListActiveRuns(ctx context.Context) ([]*models.Run, error) {
	s.RLock()
	defer s.RUnlock()

	runs := make([]*models.Run, 0, len(s.runs))
	for _, run := range s.runs {
		if run.Status == enum.TaskStatusRunning {
			runs = append(runs, run)
		}
	}
	return runs, nil
}

func (s *Store) UpdateRun(ctx context.Context, run *models.Run) error {
	s.Lock()
	defer s.Unlock()

	if run == nil {
		return nil
	}
	if _, exists := s.runs[run.ID]; !exists {
		return errors.ErrNotFound
	}
	s.runs[run.ID] = run
	return nil
}

func (s *Store) DeleteRun(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.runs[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.runs, id)
	return nil
}

func (s *Store) CreateModelResult(ctx context.Context, result *models.ModelResult) error {
	s.Lock()
	defer s.Unlock()

	if result == nil {
		return nil
	}
	result.ID = ulid.Make()
	s.modelResults[result.ID] = result
	return nil
}

func (s *Store) GetModelResult(ctx context.Context, id ulid.ULID) (*models.ModelResult, error) {
	s.RLock()
	defer s.RUnlock()

	if result, exists := s.modelResults[id]; exists {
		return result, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) ListModelResults(ctx context.Context, runID, classID ulid.ULID, prevPage *models.ULIDCursor) (*models.ModelResultPage, error) {
	s.RLock()
	defer s.RUnlock()

	out := &models.ModelResultPage{}
	in := make(map[ulid.ULID]Sortable, len(s.modelResults))
	for id, result := range s.modelResults {
		if result.RunID.Compare(runID) == 0 {
			if !classID.IsZero() && id.Compare(result.ClassID) != 0 {
				continue
			}
			in[id] = result
		}
	}
	var generic []Sortable
	generic, out.PrevPage, out.NextPage = GetPage(in, prevPage)
	for _, item := range generic {
		if result, ok := item.(*models.ModelResult); !ok {
			panic(fmt.Sprintf("item %v does not implement *models.ModelResult", item))
		} else {
			out.ModelResults = append(out.ModelResults, result)
		}
	}
	return out, nil
}

func (s *Store) ListRunningModelResults(ctx context.Context) ([]*models.ModelResult, error) {
	s.RLock()
	defer s.RUnlock()

	modelResults := make([]*models.ModelResult, 0, len(s.modelResults))
	for _, result := range s.modelResults {
		if result.Status == enum.TaskStatusRunning {
			modelResults = append(modelResults, result)
		}
	}
	return modelResults, nil
}

func (s *Store) UpdateModelResult(ctx context.Context, result *models.ModelResult) error {
	s.Lock()
	defer s.Unlock()

	if result == nil {
		return nil
	}
	if _, exists := s.modelResults[result.ID]; !exists {
		return errors.ErrNotFound
	}
	s.modelResults[result.ID] = result
	return nil
}

func (s *Store) DeleteModelResult(ctx context.Context, id ulid.ULID) error {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.modelResults[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.modelResults, id)
	return nil
}

func (s *Store) ListTaskTemplates(ctx context.Context, prevPage *models.ULIDCursor) (*models.TaskTemplatePage, error) {
	s.RLock()
	defer s.RUnlock()

	out := &models.TaskTemplatePage{}
	in := make(map[ulid.ULID]Sortable, len(s.taskTemplates))
	for id, template := range s.taskTemplates {
		in[id] = template
	}

	var generic []Sortable
	generic, out.PrevPage, out.NextPage = GetPage(in, prevPage)
	for _, item := range generic {
		if template, ok := item.(*models.TaskTemplate); !ok {
			panic(fmt.Sprintf("item %v does not implement *models.TaskTemplate", item))
		} else {
			out.TaskTemplates = append(out.TaskTemplates, template)
		}
	}
	return out, nil
}

func (s *Store) GetTaskTemplate(ctx context.Context, id ulid.ULID) (*models.TaskTemplate, error) {
	s.RLock()
	defer s.RUnlock()

	if template, exists := s.taskTemplates[id]; exists {
		return template, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) CreateTaskTemplate(ctx context.Context, template *models.TaskTemplate) error {
	s.Lock()
	defer s.Unlock()

	if template == nil {
		return nil
	}
	template.ID = ulid.Make()
	s.taskTemplates[template.ID] = template
	return nil
}
