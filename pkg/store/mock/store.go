package mock

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Store implements the store.Store interface implemented as an in-memory mock
// interface for testing and development purposes.
type Store struct {
	experiments      map[ulid.ULID]*models.Experiment
	tasks            map[ulid.ULID]*models.Task
	promptTemplates  map[ulid.ULID]*models.PromptTemplate
	messageTemplates map[ulid.ULID]*models.MessageTemplate
	metrics          map[ulid.ULID]*models.Metric
}

func Open(uri *dsn.DSN) (*Store, error) {
	store := &Store{
		experiments:      make(map[ulid.ULID]*models.Experiment),
		tasks:            make(map[ulid.ULID]*models.Task),
		promptTemplates:  make(map[ulid.ULID]*models.PromptTemplate),
		messageTemplates: make(map[ulid.ULID]*models.MessageTemplate),
		metrics:          make(map[ulid.ULID]*models.Metric),
	}
	return store, nil
}

func (s *Store) Close() error {
	return nil
}

func (s *Store) Reset() {
	s.experiments = make(map[ulid.ULID]*models.Experiment)
}

func (s *Store) SetExperimentFixture(experiment *models.Experiment) {
	s.experiments[experiment.ID] = experiment
}

func (s *Store) SetTaskFixture(task *models.Task) {
	s.tasks[task.ID] = task
}

func (s *Store) SetPromptTemplateFixture(promptTemplate *models.PromptTemplate) {
	s.promptTemplates[promptTemplate.ID] = promptTemplate
}

func (s *Store) SetMessageTemplateFixture(messageTemplate *models.MessageTemplate) {
	s.messageTemplates[messageTemplate.ID] = messageTemplate
}

func (s *Store) SetMetricFixture(metric *models.Metric) {
	s.metrics[metric.ID] = metric
}

func (s *Store) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	if experiment == nil {
		return nil
	}
	if _, exists := s.experiments[experiment.ID]; exists {
		return errors.ErrAlreadyExists
	}
	s.experiments[experiment.ID] = experiment
	return nil
}

func (s *Store) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	if experiment, exists := s.experiments[id]; exists {
		return experiment, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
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
	experiments := make([]*models.Experiment, 0, len(s.experiments))
	for _, experiment := range s.experiments {
		experiments = append(experiments, experiment)
	}
	return experiments, nil
}

func (s *Store) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.experiments[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.experiments, id)
	return nil
}

func (s *Store) CreateTask(ctx context.Context, task *models.Task) error {
	if task == nil {
		return nil
	}
	if _, exists := s.tasks[task.ID]; exists {
		return errors.ErrAlreadyExists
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

func (s *Store) UpdateTask(ctx context.Context, task *models.Task) error {
	if task == nil {
		return nil
	}
	if _, exists := s.tasks[task.ID]; !exists {
		return errors.ErrNotFound
	}
	s.tasks[task.ID] = task
	return nil
}

func (s *Store) ListTasks(ctx context.Context, experiment *models.Experiment) error {
	if experiment == nil {
		return errors.ErrNotFound
	}
	tasks := make([]*models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		if task.ExperimentID == experiment.ID {
			tasks = append(tasks, task)
		}
	}
	experiment.SetTasks(tasks)
	return nil
}

func (s *Store) DeleteTask(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.tasks[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}

func (s *Store) CreatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	if template == nil {
		return nil
	}
	if _, exists := s.promptTemplates[template.ID]; exists {
		return errors.ErrAlreadyExists
	}
	s.promptTemplates[template.ID] = template
	return nil
}

func (s *Store) GetPromptTemplate(ctx context.Context, id ulid.ULID) (*models.PromptTemplate, error) {
	if template, exists := s.promptTemplates[id]; exists {
		return template, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdatePromptTemplate(ctx context.Context, template *models.PromptTemplate) error {
	if template == nil {
		return nil
	}
	if _, exists := s.promptTemplates[template.ID]; !exists {
		return errors.ErrNotFound
	}
	s.promptTemplates[template.ID] = template
	return nil
}

func (s *Store) ListPromptTemplates(ctx context.Context, task *models.Task) error {
	if task == nil {
		return errors.ErrNotFound
	}
	promptTemplates := make([]*models.PromptTemplate, 0, len(s.promptTemplates))
	for _, template := range s.promptTemplates {
		if template.TaskID == task.ID {
			promptTemplates = append(promptTemplates, template)
		}
	}
	task.SetPromptTemplates(promptTemplates)
	return nil
}

func (s *Store) DeletePromptTemplate(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.promptTemplates[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.promptTemplates, id)
	return nil
}

func (s *Store) CreateMessageTemplate(ctx context.Context, template *models.MessageTemplate) error {
	if template == nil {
		return nil
	}
	if _, exists := s.messageTemplates[template.ID]; exists {
		return errors.ErrAlreadyExists
	}
	s.messageTemplates[template.ID] = template
	return nil
}

func (s *Store) GetMessageTemplate(ctx context.Context, id ulid.ULID) (*models.MessageTemplate, error) {
	if template, exists := s.messageTemplates[id]; exists {
		return template, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateMessageTemplate(ctx context.Context, template *models.MessageTemplate) error {
	if template == nil {
		return nil
	}
	if _, exists := s.messageTemplates[template.ID]; !exists {
		return errors.ErrNotFound
	}
	s.messageTemplates[template.ID] = template
	return nil
}

func (s *Store) ListMessageTemplates(ctx context.Context, template *models.PromptTemplate) error {
	if template == nil {
		return errors.ErrNotFound
	}
	messageTemplates := make([]*models.MessageTemplate, 0, len(s.messageTemplates))
	for _, msgTemplate := range s.messageTemplates {
		if msgTemplate.PromptTemplateID == template.ID {
			messageTemplates = append(messageTemplates, msgTemplate)
		}
	}
	template.SetMessages(messageTemplates)
	return nil
}

func (s *Store) DeleteMessageTemplate(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.messageTemplates[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.messageTemplates, id)
	return nil
}

func (s *Store) CreateMetric(ctx context.Context, metric *models.Metric) error {
	if metric == nil {
		return nil
	}
	if _, exists := s.metrics[metric.ID]; exists {
		return errors.ErrAlreadyExists
	}
	s.metrics[metric.ID] = metric
	return nil
}

func (s *Store) GetMetric(ctx context.Context, id ulid.ULID) (*models.Metric, error) {
	if metric, exists := s.metrics[id]; exists {
		return metric, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) UpdateMetric(ctx context.Context, metric *models.Metric) error {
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
	if _, exists := s.metrics[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.metrics, id)
	return nil
}
