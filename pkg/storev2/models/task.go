package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
	"go.rtnl.ai/x/slugify"
)

// A Task is a granular unit of work that can be performed by an LLM. These directly
// correspond to the well-known AI tasks such as summarization, translation, etc.
type Task struct {
	tidal.BaseModel
	AgentID     ulid.ULID      // The ID of the agent this task belongs to.
	BAOID       ulid.NullULID  // The ID of the business aligned objective for this task..
	Name        string         // The name of the task.
	Slug        string         // The slug for reference in URLs and unique lookups.
	Description string         // A brief description of the task.
	Status      enum.TaskState // The state of the task (e.g. draft, experimenting, deployed).

	// Associations
	Agent   string    // The name of the agent this task belongs to (only available in summary).
	Info    *TaskInfo // Aggregated information about the task.
	Metrics []*Metric // The metrics associated with the task.
}

// A TaskVersion is a deployed version of the task that has its state serialized into
// the Horizon JSON format and cannot be modified in any way except to be replaced by
// a later version or deleted entirely.
type TaskVersion struct {
	tidal.BaseModel
	UsageSummary
	TaskID       ulid.ULID      // The ID of the task this version belongs to.
	ExperimentID ulid.NullULID  // The ID of the experiment this version is associated with (if any).
	Version      semver.Version // The version of the task (immutable).
	State        enum.TaskState // The state of the task (e.g. draft, experimenting, deployed).
	Horizon      fields.JSONB   // The serialized and immutable Horizon invocation state.
}

// TaskInfo represents high-level counts of the task's related entities.
type TaskInfo struct {
	VersionCount    sql.NullInt64 // The number of versions associated with the task.
	ExperimentCount sql.NullInt64 // The number of experiments associated with the task.
	TestCaseCount   sql.NullInt64 // The number of test cases associated with the task.
	MetricCount     sql.NullInt64 // The number of metrics associated with the task.
}

var (
	_ tidal.Model     = (*Task)(nil)
	_ tidal.Preparer  = (*Task)(nil)
	_ tidal.Validator = (*Task)(nil)
)

var (
	_ tidal.Model     = (*TaskVersion)(nil)
	_ tidal.Validator = (*TaskVersion)(nil)
)

//===========================================================================
// Task Model Methods
//===========================================================================

var taskFields = [9]string{
	"id",
	"agent_id",
	"bao_id",
	"name",
	"slug",
	"description",
	"status",
	"created",
	"modified",
}

var taskSummaryFields = [5]string{
	"id",
	"agent",
	"name",
	"slug",
	"state",
}

func (t *Task) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return scanner.Scan(
			&t.ID,
			&t.Agent,
			&t.Name,
			&t.Slug,
			&t.Status,
		)
	default:
		t.Info = &TaskInfo{}
		return scanner.Scan(
			&t.ID,
			&t.AgentID,
			&t.BAOID,
			&t.Name,
			&t.Slug,
			&t.Description,
			&t.Status,
			&t.Created,
			&t.Modified,
			&t.Info.VersionCount,
			&t.Info.ExperimentCount,
			&t.Info.TestCaseCount,
			&t.Info.MetricCount,
		)
	}
}

func (t *Task) Fields(op tidal.Operation) []string {
	switch op {
	case tidal.List:
		return taskSummaryFields[:]
	default:
		return taskFields[:]
	}
}

func (t *Task) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "bao_id", Value: t.BAOID},
			{Name: "name", Value: t.Name},
			{Name: "slug", Value: t.Slug},
			{Name: "description", Value: t.Description},
			{Name: "status", Value: t.Status},
			{Name: "modified", Value: t.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "agent_id", Value: t.AgentID},
			{Name: "bao_id", Value: t.BAOID},
			{Name: "name", Value: t.Name},
			{Name: "slug", Value: t.Slug},
			{Name: "description", Value: t.Description},
			{Name: "status", Value: t.Status},
			{Name: "created", Value: t.Created},
			{Name: "modified", Value: t.Modified},
		}
	}
}

func (t *Task) Prepare(op tidal.Operation) {
	t.BaseModel.Prepare(op)

	if t.Slug == "" && t.Name != "" {
		t.Slug = slugify.Slugify(t.Name)
	}

	if t.Status == enum.TaskStateUnknown {
		t.Status = enum.TaskStateDraft
	}
}

func (t *Task) Validate(op tidal.Operation) (err error) {
	if t.Slug == "" {
		err = errors.Join(err, errors.ErrEmptySlug)
	}
	return err
}

//===========================================================================
// TaskVersion Model Methods
//===========================================================================

var taskVersionFields = [15]string{
	"id",
	"task_id",
	"experiment_id",
	"version",
	"state",
	"horizon",
	"invocations",
	"latency",
	"input_tokens",
	"output_tokens",
	"total_tokens",
	"api_cost",
	"energy_cost",
	"created",
	"modified",
}

func (t *TaskVersion) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.TaskID,
		&t.ExperimentID,
		&t.Version,
		&t.State,
		&t.Horizon,
		&t.Invocations,
		&t.Latency,
		&t.InputTokens,
		&t.OutputTokens,
		&t.TotalTokens,
		&t.APICost,
		&t.EnergyCost,
		&t.Created,
		&t.Modified,
	)
}

func (t *TaskVersion) Fields(_ tidal.Operation) []string {
	return taskVersionFields[:]
}

func (t *TaskVersion) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "state", Value: t.State},
			{Name: "invocations", Value: t.Invocations},
			{Name: "latency", Value: t.Latency},
			{Name: "input_tokens", Value: t.InputTokens},
			{Name: "output_tokens", Value: t.OutputTokens},
			{Name: "total_tokens", Value: t.TotalTokens},
			{Name: "api_cost", Value: t.APICost},
			{Name: "energy_cost", Value: t.EnergyCost},
			{Name: "modified", Value: t.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "task_id", Value: t.TaskID},
			{Name: "experiment_id", Value: t.ExperimentID},
			{Name: "version", Value: t.Version},
			{Name: "state", Value: t.State},
			{Name: "horizon", Value: t.Horizon},
			{Name: "invocations", Value: t.Invocations},
			{Name: "latency", Value: t.Latency},
			{Name: "input_tokens", Value: t.InputTokens},
			{Name: "output_tokens", Value: t.OutputTokens},
			{Name: "total_tokens", Value: t.TotalTokens},
			{Name: "api_cost", Value: t.APICost},
			{Name: "energy_cost", Value: t.EnergyCost},
			{Name: "created", Value: t.Created},
			{Name: "modified", Value: t.Modified},
		}
	}
}

func (t *TaskVersion) Validate(op tidal.Operation) (err error) {
	if t.TaskID.IsZero() {
		err = errors.Join(err, errors.ErrMissingTaskID)
	}

	if t.Version.IsZero() {
		err = errors.Join(err, errors.ErrSemanticVersion)
	}

	if t.Horizon.IsNull() {
		err = errors.Join(err, errors.ErrNoHorizon)
	}

	return err
}
