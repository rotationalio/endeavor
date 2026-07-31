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
	"go.rtnl.ai/x/semver"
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
	BAO     *BAO      // The business aligned objective for this task.
	Info    *TaskInfo // Aggregated information about the task.
	Metrics []*Metric // The metrics associated with the task.
	Usage   *Usage    // The usage information for the task.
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
		&t.VersionCount,
		&t.ExperimentCount,
		&t.TestCaseCount,
		&t.MetricCount,
	)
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

	// Associations
	Task         *Task           // The task this version belongs to.
	Experiment   *Experiment     // The experiment this version is associated with (if any).
	Environments []*DeployedTask // The environments this version is deployed to (if any).
	Usage        *Usage          // The usage information for the task version.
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

func (t *TaskVersion) Status() string {
	return ""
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
// DeployedTask
//=============================================================================

// DeployedTask is an association between a deployed task version and an environment.
type DeployedTask struct {
	TaskVersionID ulid.ULID        // The task version associated with this environment.
	EnvironmentID ulid.ULID        // The environment associated with this task version.
	ProviderID    ulid.NullULID    // Optional provider override for this task version in this environment.
	IsDeprecated  bool             // Marks this deployment association as deprecated.
	DeployedOn    sql.NullTime     // The time the task version was deployed to this environment.
	Created       fields.Timestamp // The time the row was created.
	Modified      fields.Timestamp // The time the row was modified.

	// Associations
	TaskVersion *TaskVersion // The task version this environment is associated with.
	Environment *Environment // The environment this task version is deployed to.
	Provider    *Provider    // The provider this task version is deployed to.
}

var (
	_ tidal.Model    = (*DeployedTask)(nil)
	_ tidal.Preparer = (*DeployedTask)(nil)
)

var DeployedTaskFields = [7]string{
	"task_version_id",
	"environment_id",
	"provider_id",
	"is_deprecated",
	"deployed_on",
	"created",
	"modified",
}

func (t *DeployedTask) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&t.TaskVersionID,
		&t.EnvironmentID,
		&t.ProviderID,
		&t.IsDeprecated,
		&t.DeployedOn,
		&t.Created,
		&t.Modified,
	)
}

func (t *DeployedTask) Fields(_ tidal.Operation) []string {
	return DeployedTaskFields[:]
}

func (t *DeployedTask) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "provider_id", Value: t.ProviderID},
			{Name: "is_deprecated", Value: t.IsDeprecated},
			{Name: "deployed_on", Value: t.DeployedOn},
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
			{Name: "deployed_on", Value: t.DeployedOn},
			{Name: "created", Value: t.Created},
			{Name: "modified", Value: t.Modified},
		}
	}
}

func (t *DeployedTask) Prepare(op tidal.Operation) {
	switch op {
	case tidal.Create:
		if t.Created.IsZero() {
			t.Created = fields.TimeNow()
		}
		if t.Modified.IsZero() {
			t.Modified = t.Created
		}
	case tidal.Update:
		t.Modified.Now()
	}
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
// TaskVersionIntegration
//=============================================================================

// TaskVersionIntegration is an association between a task version and an integration.
type TaskVersionIntegration struct {
	TaskVersionID ulid.ULID        // The task version associated with the integration.
	IntegrationID ulid.ULID        // The integration associated with this task version.
	Created       fields.Timestamp // The time the row was created.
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
	return ti.VersionCount == other.VersionCount &&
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

// Compare provides a stable total ordering over all persisted TaskVersion fields.
func (t *TaskVersion) Compare(other *TaskVersion) int {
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
	if c := t.TaskID.Compare(other.TaskID); c != 0 {
		return c
	}
	if c := CompareNullULID(t.ExperimentID, other.ExperimentID); c != 0 {
		return c
	}
	if c := CompareNullULID(t.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := t.Version.Compare(other.Version); c != 0 {
		return c
	}
	if c := CompareJSONB(t.Horizon, other.Horizon); c != 0 {
		return c
	}
	if c := t.Created.Compare(other.Created); c != 0 {
		return c
	}
	return t.Modified.Compare(other.Modified)
}

// Equal reports whether two TaskVersion values are field-for-field identical.
func (t *TaskVersion) Equal(other *TaskVersion) bool {
	if t == nil || other == nil {
		return t == other
	}
	return t.BaseModel.Equal(other.BaseModel) &&
		t.TaskID == other.TaskID &&
		CompareNullULID(t.ExperimentID, other.ExperimentID) == 0 &&
		CompareNullULID(t.UsageID, other.UsageID) == 0 &&
		t.Version == other.Version &&
		t.Horizon.Equal(other.Horizon)
}

// Compare provides a stable total ordering over all persisted DeployedTask fields.
func (t *DeployedTask) Compare(other *DeployedTask) int {
	if t == nil || other == nil {
		if t == other {
			return 0
		}
		if t == nil {
			return -1
		}
		return 1
	}

	if c := t.TaskVersionID.Compare(other.TaskVersionID); c != 0 {
		return c
	}
	if c := t.EnvironmentID.Compare(other.EnvironmentID); c != 0 {
		return c
	}
	if c := CompareNullULID(t.ProviderID, other.ProviderID); c != 0 {
		return c
	}
	switch {
	case t.IsDeprecated && !other.IsDeprecated:
		return 1
	case !t.IsDeprecated && other.IsDeprecated:
		return -1
	}
	if c := t.Created.Compare(other.Created); c != 0 {
		return c
	}
	return t.Modified.Compare(other.Modified)
}

// Equal reports whether two DeployedTask values are field-for-field identical.
func (t *DeployedTask) Equal(other *DeployedTask) bool {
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

// Compare provides a stable total ordering over all persisted TaskVersionIntegration fields.
func (t *TaskVersionIntegration) Compare(other *TaskVersionIntegration) int {
	if t == nil || other == nil {
		if t == other {
			return 0
		}
		if t == nil {
			return -1
		}
		return 1
	}

	if c := t.TaskVersionID.Compare(other.TaskVersionID); c != 0 {
		return c
	}
	if c := t.IntegrationID.Compare(other.IntegrationID); c != 0 {
		return c
	}
	return t.Created.Compare(other.Created)
}

// Equal reports whether two TaskVersionIntegration values are field-for-field identical.
func (t *TaskVersionIntegration) Equal(other *TaskVersionIntegration) bool {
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

func (t *TaskVersion) Resource() resource.Resource {
	return resource.TaskVersion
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
