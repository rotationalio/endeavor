package suite

import (
	"database/sql"
	"sync"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// NewTask returns a task row for conformance tests.
func NewTask() *models.Task {
	return &models.Task{
		AgentID:     AgentID,
		UsageID:     ulid.NullULID{},
		Name:        "Conformance Task",
		Description: sql.NullString{String: "Conformance task description", Valid: true},
		Status:      enum.TaskStateDraft,
	}
}

// UpdateTask mutates a task row for update roundtrip tests.
func UpdateTask(t *models.Task) {
	t.UsageID = ulid.NullULID{}
	t.Name = "Updated Conformance Task"
	t.Slug = "updated-conformance-task"
	t.Description = sql.NullString{String: "Updated conformance task description", Valid: true}
	t.Status = enum.TaskStateExperimenting
}

var (
	lvMu        sync.Mutex
	lastVersion = semver.MustParse("1.0.0")
)

// NewTaskVersion returns a task version row for conformance tests.
func NewTaskVersion() *models.TaskVersion {
	lvMu.Lock()
	defer lvMu.Unlock()

	lastVersion.Minor++
	version := semver.Version{
		Major: lastVersion.Major,
		Minor: lastVersion.Minor,
		Patch: lastVersion.Patch,
	}

	return &models.TaskVersion{
		TaskID:       TaskID,
		ExperimentID: ulid.NullULID{ULID: ExperimentID, Valid: true},
		UsageID:      ulid.NullULID{},
		Version:      version,
		Horizon:      fields.JSONB(`{"task":"conformance"}`),
	}
}

// UpdateTaskVersion mutates a task version row for update roundtrip tests.
func UpdateTaskVersion(t *models.TaskVersion) {
	t.UsageID = ulid.NullULID{}
}

// NewDeployedTask returns a task environment association for conformance tests.
func NewDeployedTask() *models.DeployedTask {
	return &models.DeployedTask{
		TaskVersionID: TaskVersionID,
		EnvironmentID: EnvironmentID,
		ProviderID:    ulid.NullULID{ULID: ProviderID, Valid: true},
	}
}

// UpdateDeployedTask mutates a task environment association for update tests.
func UpdateDeployedTask(t *models.DeployedTask) {
	t.ProviderID = ulid.NullULID{}
	t.IsDeprecated = true
}

// NewTaskTestCase returns a task test case association for conformance tests.
func NewTaskTestCase() *models.TaskTestCase {
	return &models.TaskTestCase{
		TaskID:     TaskID,
		TestCaseID: TestCaseID,
	}
}

// NewTaskVersionIntegration returns a task version integration association for conformance tests.
func NewTaskVersionIntegration() *models.TaskVersionIntegration {
	return &models.TaskVersionIntegration{
		TaskVersionID: TaskVersionID,
		IntegrationID: IntegrationID,
	}
}
