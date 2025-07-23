package models

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"go.rtnl.ai/ulid"
)

// A Task is a granular unit of work that can be performed by an LLM. These directly
// correspond to the well-known AI tasks such as summarization, translation, etc.
type Task struct {
	BaseModel
	WorkflowID        ulid.ULID     `json:"workflow_id"`         // The ID of the workflow this task belongs to
	Name              string        `json:"name"`                // Name of the task
	Description       string        `json:"description"`         // Brief description of the task
	Type              enum.TaskType `json:"type"`                // Type of task (e.g. summarization, translation)
	ExperimentIDs     []*Experiment `json:"experiment_ids"`      // List of experiment IDs associated with this task
	PromptTemplateIDs []ulid.ULID   `json:"prompt_template_ids"` // List of prompt template IDs associated with this task
	MetricIDs         []ulid.ULID   `json:"metric_ids"`          // List of metric IDs associated with this task
	TestCaseIDs       []ulid.ULID   `json:"test_case_ids"`       // List of test case IDs associated with this task
	workflow          *Workflow
	experiments       []*Experiment
	promptTemplates   []*PromptTemplate
	metrics           []*Metric
	testCases         []*TestCase
	numExperiments    int // Number of experiments associated with this task
}

func (t *Task) SetWorkflow(workflow *Workflow) {
	t.workflow = workflow
	t.WorkflowID = workflow.ID
}

func (t *Task) GetWorkflow() (*Workflow, error) {
	if t.workflow == nil {
		return nil, errors.ErrMissingAssociation
	}
	return t.workflow, nil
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

func (t *Task) SetPromptTemplates(templates []*PromptTemplate) {
	t.promptTemplates = templates
	t.PromptTemplateIDs = make([]ulid.ULID, len(templates))
	for i, template := range templates {
		t.PromptTemplateIDs[i] = template.ID
	}
}

func (t *Task) PromptTemplates() ([]*PromptTemplate, error) {
	if len(t.PromptTemplateIDs) == 0 {
		return nil, errors.ErrMissingAssociation
	}
	return t.promptTemplates, nil
}

func (t *Task) SetMetrics(metrics []*Metric) {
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
	if len(t.TestCaseIDs) == 0 {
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

func (t *Task) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.WorkflowID,
		&t.Name,
		&t.Description,
		&t.ExperimentIDs,
		&t.MetricIDs,
		&t.TestCaseIDs,
		&t.Created,
		&t.Modified,
	)
}

func (t *Task) ScanWithCount(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.WorkflowID,
		&t.Name,
		&t.Description,
		&t.ExperimentIDs,
		&t.MetricIDs,
		&t.TestCaseIDs,
		&t.Created,
		&t.Modified,
		&t.numExperiments,
	)
}

func (t *Task) Params() []any {
	return []any{
		sql.Named("id", t.ID),
		sql.Named("workflow_id", t.WorkflowID),
		sql.Named("name", t.Name),
		sql.Named("description", t.Description),
		sql.Named("experiment_ids", t.ExperimentIDs),
		sql.Named("metric_ids", t.MetricIDs),
		sql.Named("test_case_ids", t.TestCaseIDs),
		sql.Named("created", t.Created),
		sql.Named("modified", t.Modified),
	}
}

// A TestCase consists of a set of inputs filled into a prompt template and the
// expected output.
type TestCase struct {
	BaseModel
	TaskID     ulid.ULID       `json:"task_id"`               // The ID of the task this test case belongs to
	Inputs     TemplateArgs    `json:"inputs"`                // Map of input variables for the prompt
	Output     string          `json:"output,omitempty"`      // Expected output from the prompt in string format
	OutputType enum.OutputType `json:"output_type,omitempty"` // The type of output (e.g. text, json, etc.)
	task       *Task           // The task this test case belongs to
}

func (t *TestCase) Scan(scanner Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.TaskID,
		&t.Inputs,
		&t.Output,
		&t.OutputType,
		&t.Created,
		&t.Modified,
	)
}

func (t *TestCase) Params() []any {
	return []any{
		sql.Named("id", t.ID),
		sql.Named("task_id", t.TaskID),
		sql.Named("inputs", t.Inputs),
		sql.Named("output", t.Output),
		sql.Named("output_type", t.OutputType),
		sql.Named("created", t.Created),
		sql.Named("modified", t.Modified),
	}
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

// TypedValue contains a type and a value in order to maintain type consistency when
// serializing values to the database.
type TypedValue struct {
	Type  enum.DataType `json:"type"`  // Data type for serialization (e.g. uint, string, etc.)
	Value any           `json:"value"` // The value to be serialized
}

func (tv *TypedValue) UnmarshalJSON(data []byte) (err error) {
	var raw map[string]any
	if err = json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if t, ok := raw["type"]; ok {
		if tv.Type, err = enum.ParseDataType(t); err != nil {
			return err
		}
	} else {
		return fmt.Errorf("missing 'type' field in TypedValue")
	}

	if v, ok := raw["value"]; ok {
		switch tv.Type {
		// JSON unmarshals numbers into float64, so ensure that we convert them to the
		// intended type.
		case enum.DataTypeUInt:
			if value, ok := v.(float64); ok {
				tv.Value = uint(value)
			} else {
				return fmt.Errorf("expected uint value for DataTypeUInt, got %T", v)
			}
		case enum.DataTypeInt:
			if value, ok := v.(float64); ok {
				tv.Value = int(value)
			} else {
				return fmt.Errorf("expected int value for DataTypeInt, got %T", v)
			}
		default:
			// Direct assignment should work for most types
			tv.Value = v
		}
	} else {
		return fmt.Errorf("missing 'value' field in TypedValue")
	}

	return nil
}

// TemplateArgs is a map of string keys to typed values so that input variables to
// prompt templates can be stored in the database.
type TemplateArgs map[string]*TypedValue

func (t *TemplateArgs) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), t)
	case []byte:
		return json.Unmarshal(v, t)
	}

	return fmt.Errorf("cannot scan %T into TemplateArgs", src)
}

func (t TemplateArgs) Value() (driver.Value, error) {
	return json.Marshal(t)
}

// Convert TemplateArgs to a map[string]any for use with generic template engines.
func (t TemplateArgs) Any() map[string]any {
	result := make(map[string]any, len(t))
	for k, v := range t {
		result[k] = v.Value
	}
	return result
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

func (m *Metric) Scan(scanner Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.Name,
		&m.Description,
		&m.Type,
		&m.TaskID,
		&m.Created,
		&m.Modified,
	)
}

func (m *Metric) Params() []any {
	return []any{
		sql.Named("id", m.ID),
		sql.Named("name", m.Name),
		sql.Named("description", m.Description),
		sql.Named("type", m.Type),
		sql.Named("task_id", m.TaskID),
		sql.Named("created", m.Created),
		sql.Named("modified", m.Modified),
	}
}

type Criteria []*Criterion

func (m *Criteria) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), m)
	case []byte:
		return json.Unmarshal(v, m)
	}
	return fmt.Errorf("cannot scan %T into Criteria", src)
}

func (m Criteria) Value() (driver.Value, error) {
	return json.Marshal(m)
}
