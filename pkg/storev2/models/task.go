package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
	"go.rtnl.ai/x/slugify"
)

//=============================================================================
// Task
//=============================================================================

// A Task is a granular unit of work that can be performed by an LLM. These directly
// correspond to the well-known AI tasks such as summarization, translation, etc.
type Task struct {
	tidal.BaseModel
	AgentID     ulid.ULID      // The ID of the agent this task belongs to.
	BAOID       ulid.NullULID  // The ID of the business aligned objective for this task..
	UsageID     ulid.NullULID  // The ID of the cached usage aggregate for this task.
	Name        string         // The name of the task.
	Slug        string         // The slug for reference in URLs and unique lookups.
	Description sql.NullString // A brief description of the task.
	Status      enum.TaskState // The state of the task (e.g. draft, experimenting, deployed).

	// Associations
	Agent   string    // The name of the agent this task belongs to.
	Info    *TaskInfo // Aggregated information about the task.
	Metrics []*Metric // The metrics associated with the task.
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

var taskFields = [10]string{
	"id",
	"agent_id",
	"bao_id",
	"usage_id",
	"name",
	"slug",
	"description",
	"status",
	"created",
	"modified",
}

var taskSummaryFields = [5]string{
	"id",
	"agent_id",
	"name",
	"slug",
	"status",
}

func (t *Task) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return scanner.Scan(
			&t.ID,
			&t.AgentID,
			&t.Name,
			&t.Slug,
			&t.Status,
		)
	default:
		return scanner.Scan(
			&t.ID,
			&t.AgentID,
			&t.BAOID,
			&t.UsageID,
			&t.Name,
			&t.Slug,
			&t.Description,
			&t.Status,
			&t.Created,
			&t.Modified,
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
			{Name: "usage_id", Value: t.UsageID},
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
			{Name: "usage_id", Value: t.UsageID},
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

//=============================================================================
// TaskVersion
//=============================================================================

// A TaskVersion is a deployed version of the task that has its state serialized into
// the Horizon JSON format and cannot be modified in any way except to be replaced by
// a later version or deleted entirely.
type TaskVersion struct {
	tidal.BaseModel
	TaskID       ulid.ULID      // The ID of the task this version belongs to.
	ExperimentID ulid.NullULID  // The ID of the experiment this version is associated with (if any).
	UsageID      ulid.NullULID  // The ID of the persisted usage aggregate row for this version.
	Version      semver.Version // The version of the task (immutable).
	Horizon      fields.JSONB   // The serialized and immutable Horizon invocation state.
}

var (
	_ tidal.Model     = (*TaskVersion)(nil)
	_ tidal.Validator = (*TaskVersion)(nil)
)

var taskVersionFields = [8]string{
	"id",
	"task_id",
	"experiment_id",
	"usage_id",
	"version",
	"horizon",
	"created",
	"modified",
}

func (t *TaskVersion) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.ID,
		&t.TaskID,
		&t.ExperimentID,
		&t.UsageID,
		&t.Version,
		&t.Horizon,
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
			{Name: "usage_id", Value: t.UsageID},
			{Name: "modified", Value: t.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
			{Name: "task_id", Value: t.TaskID},
			{Name: "experiment_id", Value: t.ExperimentID},
			{Name: "usage_id", Value: t.UsageID},
			{Name: "version", Value: t.Version},
			{Name: "horizon", Value: t.Horizon},
			{Name: "created", Value: t.Created},
			{Name: "modified", Value: t.Modified},
		}
	}
}

func (t *TaskVersion) Validate(_ tidal.Operation) (err error) {
	return joinValidation(err,
		requireNotZero(t.TaskID, errors.ErrMissingTaskID),
		requireNotZero(t.Version, errors.ErrSemanticVersion),
		requireNotNull(t.Horizon, errors.ErrNoHorizon),
	)
}

//=============================================================================
// TaskEnvironment
//=============================================================================

// TaskEnvironment is an association between a deployed task version and an environment.
type TaskEnvironment struct {
	TaskVersionID ulid.ULID     // The task version associated with this environment.
	EnvironmentID ulid.ULID     // The environment associated with this task version.
	ProviderID    ulid.NullULID // Optional provider override for this task version in this environment.
	IsDeprecated  bool          // Marks this deployment association as deprecated.
	Created       time.Time     // The time the row was created.
	Modified      time.Time     // The time the row was modified.
}

var (
	_ tidal.Model    = (*TaskEnvironment)(nil)
	_ tidal.Preparer = (*TaskEnvironment)(nil)
)

var taskEnvironmentFields = [6]string{
	"task_version_id",
	"environment_id",
	"provider_id",
	"is_deprecated",
	"created",
	"modified",
}

func (t *TaskEnvironment) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.TaskVersionID,
		&t.EnvironmentID,
		&t.ProviderID,
		&t.IsDeprecated,
		&t.Created,
		&t.Modified,
	)
}

func (t *TaskEnvironment) Fields(_ tidal.Operation) []string {
	return taskEnvironmentFields[:]
}

func (t *TaskEnvironment) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "provider_id", Value: t.ProviderID},
			{Name: "is_deprecated", Value: t.IsDeprecated},
			{Name: "modified", Value: t.Modified},
			{Name: "task_version_id", Value: t.TaskVersionID},
			{Name: "environment_id", Value: t.EnvironmentID},
		}
	default:
		return []sql.NamedArg{
			{Name: "task_version_id", Value: t.TaskVersionID},
			{Name: "environment_id", Value: t.EnvironmentID},
			{Name: "provider_id", Value: t.ProviderID},
			{Name: "is_deprecated", Value: t.IsDeprecated},
			{Name: "created", Value: t.Created},
			{Name: "modified", Value: t.Modified},
		}
	}
}

func (t *TaskEnvironment) Prepare(op tidal.Operation) {
	now := time.Now().UTC()
	switch op {
	case tidal.Create:
		if t.Created.IsZero() {
			t.Created = now
		}
		if t.Modified.IsZero() {
			t.Modified = now
		}
	case tidal.Update:
		t.Modified = now
	}
}

//=============================================================================
// TaskTestCase
//=============================================================================

// TaskTestCase is an association between a task and a test case.
type TaskTestCase struct {
	TaskID     ulid.ULID // The task associated with the test case.
	TestCaseID ulid.ULID // The test case associated with the task.
	Created    time.Time // The time the row was created.
}

var (
	_ tidal.Model    = (*TaskTestCase)(nil)
	_ tidal.Preparer = (*TaskTestCase)(nil)
)

var taskTestCaseFields = [3]string{
	"task_id",
	"test_case_id",
	"created",
}

func (t *TaskTestCase) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.TaskID,
		&t.TestCaseID,
		&t.Created,
	)
}

func (t *TaskTestCase) Fields(_ tidal.Operation) []string {
	return taskTestCaseFields[:]
}

func (t *TaskTestCase) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "task_id", Value: t.TaskID},
		{Name: "test_case_id", Value: t.TestCaseID},
		{Name: "created", Value: t.Created},
	}
}

func (t *TaskTestCase) Prepare(op tidal.Operation) {
	if op == tidal.Create && t.Created.IsZero() {
		t.Created = time.Now().UTC()
	}
}

//=============================================================================
// TaskVersionIntegration
//=============================================================================

// TaskVersionIntegration is an association between a task version and an integration.
type TaskVersionIntegration struct {
	TaskVersionID ulid.ULID // The task version associated with the integration.
	IntegrationID ulid.ULID // The integration associated with this task version.
	Created       time.Time // The time the row was created.
}

var (
	_ tidal.Model    = (*TaskVersionIntegration)(nil)
	_ tidal.Preparer = (*TaskVersionIntegration)(nil)
)

var taskVersionIntegrationFields = [3]string{
	"task_version_id",
	"integration_id",
	"created",
}

func (t *TaskVersionIntegration) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.TaskVersionID,
		&t.IntegrationID,
		&t.Created,
	)
}

func (t *TaskVersionIntegration) Fields(_ tidal.Operation) []string {
	return taskVersionIntegrationFields[:]
}

func (t *TaskVersionIntegration) Params(_ tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "task_version_id", Value: t.TaskVersionID},
		{Name: "integration_id", Value: t.IntegrationID},
		{Name: "created", Value: t.Created},
	}
}

func (t *TaskVersionIntegration) Prepare(op tidal.Operation) {
	if op == tidal.Create && t.Created.IsZero() {
		t.Created = time.Now().UTC()
	}
}
