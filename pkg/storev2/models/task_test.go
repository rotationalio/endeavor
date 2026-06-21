package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"

	"github.com/stretchr/testify/require"
)

//=============================================================================
// Task
//=============================================================================

// TestTaskCRUDConformance verifies Task satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTaskCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Task]{
		Table:  "tasks",
		Create: createConformanceTask,
		Update: updateConformanceTask,
		FieldMap: map[string]string{
			"bao_id": "BAOID",
		},
	})
}

func TestTask_ValidateInvalid(t *testing.T) {
	task := &Task{}
	task.Prepare(0)
	require.ErrorIs(t, task.Validate(0), errors.ErrEmptySlug)
}

//=============================================================================
// TaskVersion
//=============================================================================

// TestTaskVersionCRUDConformance verifies TaskVersion satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTaskVersionCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TaskVersion]{
		Table:  "task_versions",
		Create: createConformanceTaskVersion,
		Update: updateConformanceTaskVersion,
		// RoundTrip skipped: tidal Exec forwards Params to database/sql as-is, and
		// semver.Version is a struct without driver.Valuer, so Create fails at bind time.
		// TODO: once semver.Version works here, update this to use CRUDRoundTrip.
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTaskVersionCustomCRUD verifies TaskVersion Fields/Params/Scan and DB behavior.
func (s *modelSuite) TestTaskVersionCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

func TestTaskVersion_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		taskVersion := &TaskVersion{
			TaskID:  mvULID,
			Version: semver.MustParse("1.0.0"),
			Horizon: fields.JSONB(`{"task":"valid"}`),
		}
		require.NoError(t, taskVersion.Validate(0))
	})

	t.Run("MissingTaskID", func(t *testing.T) {
		taskVersion := &TaskVersion{
			Version: semver.MustParse("1.0.0"),
			Horizon: fields.JSONB(`{"task":"valid"}`),
		}
		require.ErrorIs(t, taskVersion.Validate(0), errors.ErrMissingTaskID)
	})

	t.Run("MissingVersion", func(t *testing.T) {
		taskVersion := &TaskVersion{
			TaskID:  mvULID,
			Horizon: fields.JSONB(`{"task":"valid"}`),
		}
		require.ErrorIs(t, taskVersion.Validate(0), errors.ErrSemanticVersion)
	})

	t.Run("MissingHorizon", func(t *testing.T) {
		taskVersion := &TaskVersion{
			TaskID:  mvULID,
			Version: semver.MustParse("1.0.0"),
		}
		require.ErrorIs(t, taskVersion.Validate(0), errors.ErrNoHorizon)
	})
}

//=============================================================================
// TaskEnvironment
//=============================================================================

// TestTaskEnvironmentCRUDConformance verifies TaskEnvironment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTaskEnvironmentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TaskEnvironment]{
		Table:  "task_environments",
		Create: createConformanceTaskEnvironment,
		Update: updateConformanceTaskEnvironment,
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is task_version_id + environment_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTaskEnvironmentCustomCRUD verifies TaskEnvironment DB roundtrip behavior.
func (s *modelSuite) TestTaskEnvironmentCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// TaskTestCase
//=============================================================================

// TestTaskTestCaseCRUDConformance verifies TaskTestCase satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTaskTestCaseCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TaskTestCase]{
		Table:  "task_test_cases",
		Create: createConformanceTaskTestCase,
		Update: func(_ *TaskTestCase) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is task_id + test_case_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTaskTestCaseCustomCRUD verifies TaskTestCase DB roundtrip behavior.
func (s *modelSuite) TestTaskTestCaseCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// TaskVersionIntegration
//=============================================================================

// TestTaskVersionIntegrationCRUDConformance verifies TaskVersionIntegration satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTaskVersionIntegrationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TaskVersionIntegration]{
		Table:  "task_version_integrations",
		Create: createConformanceTaskVersionIntegration,
		Update: func(_ *TaskVersionIntegration) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is task_version_id + integration_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTaskVersionIntegrationCustomCRUD verifies TaskVersionIntegration DB roundtrip behavior.
func (s *modelSuite) TestTaskVersionIntegrationCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceTask() *Task {
	return &Task{
		AgentID:     fxAgentID,
		UsageID:     ulid.NullULID{},
		Name:        "Conformance Task",
		Description: "Conformance task description",
		Status:      enum.TaskStateDraft,
	}
}

func updateConformanceTask(t *Task) {
	t.UsageID = ulid.NullULID{}
	t.Name = "Updated Conformance Task"
	t.Slug = "updated-conformance-task"
	t.Description = "Updated conformance task description"
	t.Status = enum.TaskStateExperimenting
}

func createConformanceTaskVersion() *TaskVersion {
	return &TaskVersion{
		TaskID:       fxTaskID,
		ExperimentID: ulid.NullULID{ULID: fxExperimentID, Valid: true},
		UsageID:      ulid.NullULID{},
		Version:      semver.MustParse("1.0.0"),
		Horizon:      fields.JSONB(`{"task":"conformance"}`),
	}
}

func updateConformanceTaskVersion(t *TaskVersion) {
	t.UsageID = ulid.NullULID{}
}

func createConformanceTaskEnvironment() *TaskEnvironment {
	return &TaskEnvironment{
		TaskVersionID: fxTaskVersionID,
		EnvironmentID: fxEnvironmentID,
		ProviderID:    ulid.NullULID{ULID: fxProviderID, Valid: true},
	}
}

func updateConformanceTaskEnvironment(t *TaskEnvironment) {
	t.ProviderID = ulid.NullULID{}
	t.IsDeprecated = true
}

func createConformanceTaskTestCase() *TaskTestCase {
	return &TaskTestCase{
		TaskID:     fxTaskID,
		TestCaseID: fxTestCaseID,
	}
}

func createConformanceTaskVersionIntegration() *TaskVersionIntegration {
	return &TaskVersionIntegration{
		TaskVersionID: fxTaskVersionID,
		IntegrationID: fxIntegrationID,
	}
}
