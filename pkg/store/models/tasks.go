package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/media"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

// A Task is a granular unit of work that can be performed by an LLM. These directly
// correspond to the well-known AI tasks such as summarization, translation, etc.
type Task struct {
	BaseModel
	AgentID        ulid.ULID      // The ID of the agent this task belongs to
	Name           string         // Name of the task
	Slug           string         // Slug for reference in URLs
	Description    string         // Brief description of the task
	State          enum.TaskState // State of the task (e.g. draft, experimenting, deployed)
	InputType      media.Type     // The type of input expected for the task (e.g. text/plain)
	OutputType     media.Type     // The type of output expected from the task (e.g. text/plain)
	numExperiments sql.NullInt64  // Number of experiments associated with this task
	numTestCases   sql.NullInt64  // Number of test cases associated with this task
	numMetrics     sql.NullInt64  // Number of metrics associated with this task
	metrics        []*Metric      // Metrics associated with this task
	testcases      []*TestCase    // Test cases associated with this task
}

type TaskPage struct {
	Page
	Tasks []*Task
}

var _ Model = (*Task)(nil)

//===========================================================================
// Database Methods
//===========================================================================

// Prepare updates the ID and timestamps of the base model and also updates the slug.
func (e *Task) Prepare() (created bool, err error) {
	if e.Slug == "" && e.Name != "" {
		e.Slug = slugify.Slugify(e.Name)
	}

	if created, err = e.BaseModel.Prepare(); err != nil {
		return created, err
	}

	if !created && (len(e.metrics) > 0 || len(e.testcases) > 0) {
		return created, errors.ErrUpdateAssociations
	}

	if e.State == enum.TaskStateUnknown {
		e.State = enum.TaskStateDraft
	}

	return created, nil
}

func (e *Task) Scan(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.AgentID,
		&e.Name,
		&e.Slug,
		&e.Description,
		&e.State,
		&e.InputType,
		&e.OutputType,
		&e.Created,
		&e.Modified,
		&e.numExperiments,
		&e.numTestCases,
		&e.numMetrics,
	)
}

func (e *Task) ScanSummary(scanner Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.AgentID,
		&e.Name,
		&e.Slug,
		&e.Description,
		&e.State,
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
		e.State,
		e.InputType,
		e.OutputType,
		e.Created,
		e.Modified,
	}
}

func (e *Task) UpdateParams() []any {
	return []any{
		e.Name,
		e.Slug,
		e.Description,
		e.State,
		e.InputType,
		e.OutputType,
		e.Modified,
		e.ID,
	}
}

//===========================================================================
// Helper Methods
//===========================================================================

func (e *Task) CountExperiments() int64 {
	return e.numExperiments.Int64
}

func (e *Task) CountTestCases() int64 {
	return e.numTestCases.Int64
}

func (e *Task) CountMetrics() int64 {
	return e.numMetrics.Int64
}

//===========================================================================
// Associations
//===========================================================================

func (e *Task) SetMetrics(metrics []*Metric) {
	e.metrics = metrics
}

func (e *Task) AddMetrics(metrics ...*Metric) {
	e.metrics = append(e.metrics, metrics...)
}

func (e *Task) Metrics() []*Metric {
	return e.metrics
}

func (e *Task) SetTestCases(testcases []*TestCase) {
	e.testcases = testcases
}

func (e *Task) TestCases() []*TestCase {
	return e.testcases
}
