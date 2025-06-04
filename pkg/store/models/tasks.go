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

// A TestCase consists of a set of inputs filled into a prompt template and the
// expected output.
type TestCase struct {
	BaseModel
	TaskID     ulid.ULID       // The ID of the task this test case belongs to
	Inputs     TemplateArgs    // Map of input variables for the prompt
	Output     string          // Expected output from the prompt in string format
	OutputType enum.OutputType // The type of output (e.g. text, json, etc.)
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
