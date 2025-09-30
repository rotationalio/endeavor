package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

// A Task is a granular unit of work that can be performed by an LLM. These directly
// correspond to the well-known AI tasks such as summarization, translation, etc.
type Task struct {
	BaseModel
	AgentID        ulid.ULID     // The ID of the agent this task belongs to
	Name           string        // Name of the task
	Slug           string        // Slug for reference in URLs
	Description    string        // Brief description of the task
	InputType      enum.MimeType // The type of input expected for the task (e.g. text/plain)
	OutputType     enum.MimeType // The type of output expected from the task (e.g. text/plain)
	ExperimentIDs  []ulid.ULID   // List of experiment IDs associated with this task
	MetricIDs      []ulid.ULID   // List of metric IDs associated with this task
	TestCaseIDs    []ulid.ULID   // List of test case IDs associated with this task
	experiments    []*Experiment
	metrics        []*Metric
	testCases      []*TestCase
	numExperiments int // Number of experiments associated with this task
}

type TaskPage struct {
	Page
	Tasks []*Task
}

var _ Model = (*Task)(nil)

//===========================================================================
// Scanning and Params
//===========================================================================

func (e *Task) Scan(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.AgentID,
		&e.Name,
		&e.Slug,
		&e.Description,
		&e.InputType,
		&e.OutputType,
		&e.Created,
		&e.Modified,
	)
}

func (e *Task) Params() []any {
	return []any{
		e.ID,
		e.AgentID,
		e.Name,
		e.Slug,
		e.Description,
		e.InputType,
		e.OutputType,
		e.Created,
		e.Modified,
	}
}

// Prepare updates the ID and timestamps of the base model and also updates the slug.
func (e *Task) Prepare() (created bool, err error) {
	if e.Slug == "" && e.Name != "" {
		e.Slug = slugify.Slugify(e.Name)
	}
	return e.BaseModel.Prepare()
}

//===========================================================================
// Helper Methods
//===========================================================================

func (e *Task) NumExperiments() int {
	if len(e.experiments) > 0 {
		return len(e.experiments)
	}
	return e.numExperiments
}

//===========================================================================
// Associations
//===========================================================================

func (t *Task) SetExperiments(exps []*Experiment) {
	t.experiments = exps
	t.numExperiments = len(exps)
}

func (t *Task) Experiments() ([]*Experiment, error) {
	if t.experiments == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.experiments, nil
}

func (t *Task) SetMetrics(metrics []*Metric) {
	t.metrics = metrics
	t.MetricIDs = make([]ulid.ULID, len(metrics))
	for i, metric := range metrics {
		t.MetricIDs[i] = metric.ID
	}
}

func (t *Task) Metrics() ([]*Metric, error) {
	if t.metrics == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.metrics, nil
}

func (t *Task) SetTestCases(testCases []*TestCase) {
	t.testCases = testCases
	t.TestCaseIDs = make([]ulid.ULID, len(testCases))
	for i, tc := range testCases {
		t.TestCaseIDs[i] = tc.ID
	}
}

func (t *Task) TestCases() ([]*TestCase, error) {
	if t.testCases == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.testCases, nil
}
