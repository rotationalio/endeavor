package models

import (
	"database/sql"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"go.rtnl.ai/ulid"
)

// An experiment is created by principal investigators to test a hypothesis. It
// contains a set of tasks, input and output specifications, and evaluation metrics.
// Experiments are repeatable and can be run with specific parameters.
type Experiment struct {
	BaseModel
	Name        string  // Name of the experiment
	Description string  // Brief description of the experiment
	tasks       []*Task // List of tasks associated with this experiment
	numTasks    int     // Number of tasks associated with this experiment
	runs        []*Run  // List of runs associated with this experiment
	numRuns     int     // Number of runs associated with this experiment
}

func (e *Experiment) Scan(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.Name,
		&e.Description,
		&e.Created,
		&e.Modified,
	)
}

func (e *Experiment) ScanWithCount(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.Name,
		&e.Description,
		&e.Created,
		&e.Modified,
		&e.numTasks,
		&e.numRuns,
	)
}

func (e *Experiment) Params() []any {
	return []any{
		sql.Named("id", e.ID),
		sql.Named("name", e.Name),
		sql.Named("description", e.Description),
		sql.Named("created", e.Created),
		sql.Named("modified", e.Modified),
	}
}

func (e *Experiment) SetTasks(tasks []*Task) {
	e.tasks = tasks
	e.numTasks = len(tasks)
}

func (e *Experiment) Tasks() ([]*Task, error) {
	if e.tasks == nil {
		return nil, errors.ErrMissingAssociation
	}
	return e.tasks, nil
}

func (e *Experiment) NumTasks() int {
	if len(e.tasks) > 0 {
		return len(e.tasks)
	}
	return e.numTasks
}

func (e *Experiment) SetRuns(runs []*Run) {
	e.runs = runs
	e.numRuns = len(runs)
}

func (e *Experiment) Runs() ([]*Run, error) {
	if e.runs == nil {
		return nil, errors.ErrMissingAssociation
	}
	return e.runs, nil
}

func (e *Experiment) NumRuns() int {
	if len(e.runs) > 0 {
		return len(e.runs)
	}
	return e.numRuns
}

// A Run is a single execution of an experiment with specific parameters.
type Run struct {
	BaseModel
	Status       enum.TaskStatus // Status of the run (e.g. created, running, completed)
	Parameters   map[string]any  // Parameters used for this run
	Results      []*ModelResult  // List of results from this run
	ExperimentID ulid.ULID       // The ID of the experiment this run belongs to
	TaskID       ulid.ULID       // The ID of the task this run belongs to
}

// A Model is used to generate outputs for a test case.
type Model struct {
	BaseModel
	Name          string         // Name of the model
	Description   string         // Brief description of the model
	Provider      string         // The provider of the model (e.g. OpenAI, Anthropic)
	NumParameters sql.NullString // String representing the number of parameters in the model
	VocabSize     sql.NullString // String representing the size of the model's vocabulary
	ContextSize   sql.NullString // String representing the context size of the model
	TestCases     []*TestCase    // List of test cases associated with this model
}

// A Result is an output associated with a test case which includes the generated
// output.
type ModelResult struct {
	BaseModel
	Output     string    // The generated output from the model
	ModelID    ulid.ULID // The ID of the model this result belongs to
	TestCaseID ulid.ULID // The ID of the test case this result belongs to
}

// A TestCase consists of a set of inputs filled into a prompt template and the
// expected output.
type TestCase struct {
	BaseModel
	PromptTemplateID ulid.ULID       // The prompt template to be populated
	Inputs           map[string]any  // Map of input variables for the prompt
	Output           string          // Expected output from the prompt in string format
	OutputType       enum.OutputType // The type of output (e.g. text, json, etc.)
	RenderedPrompt   string          // The rendered prompt after populating the template
}

// Metric defines a single metric for evaluating the output of a task.
type Metric struct {
	BaseModel
	TaskID      ulid.ULID       // The ID of the task this metric belongs to
	Name        string          // Name of the evaluation criterion provided by the user
	Description string          // Brief description of the evaluation criterion
	Type        enum.MetricType // How the metric is measured (e.g. boolean, likert)
	task        *Task           // The task this metric belongs to
}

func (m *Metric) Scan(scanner Scanner) error {
	return scanner.Scan(
		&m.ID,
		&m.TaskID,
		&m.Name,
		&m.Description,
		&m.Type,
		&m.Created,
		&m.Modified,
	)
}

func (m *Metric) Params() []any {
	return []any{
		sql.Named("id", m.ID),
		sql.Named("task_id", m.TaskID),
		sql.Named("name", m.Name),
		sql.Named("description", m.Description),
		sql.Named("type", m.Type),
		sql.Named("created", m.Created),
		sql.Named("modified", m.Modified),
	}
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
