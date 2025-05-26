package models

import (
	"database/sql"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"go.rtnl.ai/ulid"
)

// A task is a testable unit of work in an experiment, which usually involves sending a
// prompt to a model.
type Task struct {
	BaseModel
	ExperimentID       ulid.ULID         // The ID of the experiment this task belongs to
	Name               string            // Name of the task
	Description        string            // Brief description of the task
	Type               enum.TaskType     // Type of task (e.g. translation, summarization)
	experiment         *Experiment       // The experiment this task belongs to
	promptTemplates    []*PromptTemplate // List of prompt templates associated with this task
	numPromptTemplates int               // Number of prompt templates associated with this task
	testCases          []*TestCase       // List of test cases associated with this task
	numTestCases       int               // Number of test cases associated with this task
	metrics            []*Metric         // List of metrics for evaluating the task
	numMetrics         int               // Number of metrics associated with this task
}

func (t *Task) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.ExperimentID,
		&t.Name,
		&t.Description,
		&t.Type,
		&t.Created,
		&t.Modified,
	)
}

func (t *Task) ScanWithCount(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.ExperimentID,
		&t.Name,
		&t.Description,
		&t.Type,
		&t.Created,
		&t.Modified,
		&t.numPromptTemplates,
		&t.numMetrics,
	)
}

func (t *Task) Params() []any {
	return []any{
		sql.Named("id", t.ID),
		sql.Named("experiment_id", t.ExperimentID),
		sql.Named("name", t.Name),
		sql.Named("description", t.Description),
		sql.Named("type", t.Type),
		sql.Named("created", t.Created),
		sql.Named("modified", t.Modified),
	}
}

func (t *Task) SetExperiment(experiment *Experiment) {
	t.experiment = experiment
	if experiment != nil {
		t.ExperimentID = experiment.ID
	}
}

func (t *Task) Experiment() (*Experiment, error) {
	if t.experiment == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.experiment, nil
}

func (t *Task) SetPromptTemplates(templates []*PromptTemplate) {
	t.promptTemplates = templates
	t.numPromptTemplates = len(templates)
}

func (t *Task) PromptTemplates() ([]*PromptTemplate, error) {
	if t.promptTemplates == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.promptTemplates, nil
}

func (t *Task) NumPromptTemplates() int {
	if len(t.promptTemplates) > 0 {
		return len(t.promptTemplates)
	}
	return t.numPromptTemplates
}

func (t *Task) SetTestCases(testCases []*TestCase) {
	t.testCases = testCases
	t.numTestCases = len(testCases)
}

func (t *Task) TestCases() ([]*TestCase, error) {
	if t.testCases == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.testCases, nil
}

func (t *Task) NumTestCases() int {
	if len(t.testCases) > 0 {
		return len(t.testCases)
	}
	return t.numTestCases
}

func (t *Task) SetMetrics(metrics []*Metric) {
	t.metrics = metrics
	t.numMetrics = len(metrics)
}

func (t *Task) Metrics() ([]*Metric, error) {
	if t.metrics == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.metrics, nil
}

func (t *Task) NumMetrics() int {
	if len(t.metrics) > 0 {
		return len(t.metrics)
	}
	return t.numMetrics
}
