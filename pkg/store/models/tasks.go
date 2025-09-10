package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slug"
	"go.rtnl.ai/ulid"
)

// A Task is a granular unit of work that can be performed by an LLM. These directly
// correspond to the well-known AI tasks such as summarization, translation, etc.
type Task struct {
	BaseModel
	AgentID        ulid.ULID     `json:"agent_id"`       // The ID of the agent this task belongs to
	Name           string        `json:"name"`           // Name of the task
	Slug           string        `json:"slug"`           // Slug for reference in URLs
	Description    string        `json:"description"`    // Brief description of the task
	OutputType     enum.MimeType `json:"output_type"`    // The type of output expected from the task (e.g. text/plain)
	ExperimentIDs  []ulid.ULID   `json:"experiment_ids"` // List of experiment IDs associated with this task
	MetricIDs      []ulid.ULID   `json:"metric_ids"`     // List of metric IDs associated with this task
	TestCaseIDs    []ulid.ULID   `json:"test_case_ids"`  // List of test case IDs associated with this task
	experiments    []*Experiment
	metrics        []*Metric
	testCases      []*TestCase
	numExperiments int // Number of experiments associated with this task
}

// Create a readable slug that includes some randomness from the ID to reduce the
// probability of collisions.
func (t *Task) MakeSlug() {
	t.Slug = slug.Make(t.Name + "-" + t.ID.String()[22:26])
}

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
	if len(t.MetricIDs) == 0 {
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

func (e *Task) NumExperiments() int {
	if len(e.experiments) > 0 {
		return len(e.experiments)
	}
	return e.numExperiments
}

// A TestCase consists of a set of inputs filled into a prompt template and the
// expected output.
type TestCase struct {
	BaseModel
	TaskID         ulid.ULID        `json:"task_id"`                   // The ID of the task this test case belongs to
	Name           string           `json:"name"`                      // Name of the test case
	InputContext   *TemplateContext `json:"input_context"`             // Input context to be filled into the prompt
	ExpectedOutput string           `json:"expected_output,omitempty"` // Expected output from the prompt in string format
	OutputType     enum.MimeType    `json:"output_type,omitempty"`     // The type of output (e.g. text, json, etc.)
	task           *Task            // The task this test case belongs to
}

func (t *TestCase) SetTask(task *Task) {
	t.TaskID = task.ID
}

func (t *TestCase) Task() (*Task, error) {
	if t.TaskID.IsZero() {
		return nil, errors.ErrMissingAssociation
	}
	return t.task, nil
}

// A single evaluation criterion to assess the output of a task.
type Criterion struct {
	Name        string          `json:"name"`        // Name of the evaluation criterion provided by the user
	Description string          `json:"description"` // Brief description of the evaluation criterion
	Type        enum.MetricType `json:"type"`        // How the metric is measured (e.g. boolean, likert)
}

// Metric defines a single metric for evaluating the output of a task.
type Metric struct {
	BaseModel
	Criterion
	TaskID ulid.ULID `json:"task_id"` // The ID of the task this metric belongs to
	task   *Task     // The task this metric belongs to
}

func (m *Metric) SetTask(task *Task) {
	m.task = task
	if task != nil {
		m.TaskID = task.ID
	}
}

func (m *Metric) Task() (*Task, error) {
	if m.task == nil {
		return nil, errors.ErrMissingAssociation
	}
	return m.task, nil
}

type Criteria []*Criterion
