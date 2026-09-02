package models

import (
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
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
	Agent *Agent    // The agent this task belongs to.
	Info  *TaskInfo // Aggregated information about the task.
	Usage *Usage    // The usage information for the task.

	// TODO: add these associations:
	BAO     *BAO      // The business aligned objective for this task.
	Metrics []*Metric // The metrics associated with the task.
}

// TaskInfo represents high-level counts of the task's related entities.
type TaskInfo struct {
	ReleaseCount    sql.NullInt64 // The number of releases associated with the task.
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

var taskSummaryFields = [8]string{
	"id",
	"agent_id",
	"name",
	"slug",
	"description",
	"status",
	"created",
	"modified",
}

func (t *Task) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return scanner.Scan(
			&t.ID,
			&t.AgentID,
			&t.Name,
			&t.Slug,
			&t.Description,
			&t.Status,
			&t.Created,
			&t.Modified,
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

//============================================================================
// TaskInfo
//============================================================================

func (t *TaskInfo) Scan(scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.ReleaseCount,
		&t.ExperimentCount,
		&t.TestCaseCount,
		&t.MetricCount,
	)
}

//=============================================================================
// TaskTestCase
//=============================================================================

// TaskTestCase is an association between a task and a test case.
type TaskTestCase struct {
	TaskID     ulid.ULID        // The task associated with the test case.
	TestCaseID ulid.ULID        // The test case associated with the task.
	Created    fields.Timestamp // The time the row was created.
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
		t.Created = fields.TimeNow()
	}
}

//=============================================================================
// Equality and Comparison
//=============================================================================

// Equal reports whether two TaskInfo values have the same aggregate fields.
func (ti *TaskInfo) Equal(other *TaskInfo) bool {
	if ti == nil || other == nil {
		return ti == other
	}
	return ti.ReleaseCount == other.ReleaseCount &&
		ti.ExperimentCount == other.ExperimentCount &&
		ti.TestCaseCount == other.TestCaseCount &&
		ti.MetricCount == other.MetricCount
}

// Compare provides a stable total ordering over all persisted Task fields.
func (t *Task) Compare(other *Task) int {
	if t == nil || other == nil {
		if t == other {
			return 0
		}
		if t == nil {
			return -1
		}
		return 1
	}

	if c := t.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := t.AgentID.Compare(other.AgentID); c != 0 {
		return c
	}
	if c := CompareNullULID(t.BAOID, other.BAOID); c != 0 {
		return c
	}
	if c := CompareNullULID(t.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := strings.Compare(t.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(t.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(t.Description, other.Description); c != 0 {
		return c
	}
	switch {
	case t.Status < other.Status:
		return -1
	case t.Status > other.Status:
		return 1
	}
	if c := t.Created.Compare(other.Created); c != 0 {
		return c
	}
	return t.Modified.Compare(other.Modified)
}

// Equal reports whether two Task values are field-for-field identical,
// excluding in-memory association fields (Agent name, Info, Metrics).
func (t *Task) Equal(other *Task) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.Compare(other) == 0
}

// Compare provides a stable total ordering over all persisted TaskTestCase fields.
func (t *TaskTestCase) Compare(other *TaskTestCase) int {
	if t == nil || other == nil {
		if t == other {
			return 0
		}
		if t == nil {
			return -1
		}
		return 1
	}

	if c := t.TaskID.Compare(other.TaskID); c != 0 {
		return c
	}
	if c := t.TestCaseID.Compare(other.TestCaseID); c != 0 {
		return c
	}
	return t.Created.Compare(other.Created)
}

// Equal reports whether two TaskTestCase values are field-for-field identical.
func (t *TaskTestCase) Equal(other *TaskTestCase) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.Compare(other) == 0
}

//============================================================================
// Resource and Identifiers
//============================================================================

func (t *Task) Resource() resource.Resource {
	return resource.Task
}

func (t *Task) Identifiers() []sql.NamedArg {
	if !t.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: t.ID},
		}
	}
	if t.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: t.Slug},
		}
	}
	// Store should return an error if no identifier is provided.
	return nil
}

func (t *Task) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		t.ID = id
	case string:
		t.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}
