package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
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
		Create: suite.NewTask,
		Update: suite.UpdateTask,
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
		Create: suite.NewTaskVersion,
		Update: suite.UpdateTaskVersion,
	})
}

func TestTaskVersion_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		taskVersion := &TaskVersion{
			TaskID:  suite.MockULID,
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
			TaskID:  suite.MockULID,
			Horizon: fields.JSONB(`{"task":"valid"}`),
		}
		require.ErrorIs(t, taskVersion.Validate(0), errors.ErrSemanticVersion)
	})

	t.Run("MissingHorizon", func(t *testing.T) {
		taskVersion := &TaskVersion{
			TaskID:  suite.MockULID,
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
		Create: suite.NewTaskEnvironment,
		Update: suite.UpdateTaskEnvironment,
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
		Create: suite.NewTaskTestCase,
		Update: func(_ *TaskTestCase) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is task_id + test_case_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTaskTestCaseCustomCRUD verifies TaskTestCase DB roundtrip behavior.
func (s *modelSuite) TestTaskTestCaseCustomCRUD() {
	testCompositeRoundTrip(s, "task_test_cases", []string{"task_id", "test_case_id"},
		func() *TaskTestCase { return suite.NewTaskTestCase() },
		func(row *TaskTestCase) []sql.NamedArg {
			return []sql.NamedArg{
				sql.Named("task_id", row.TaskID),
				sql.Named("test_case_id", row.TestCaseID),
			}
		},
	)
}

//=============================================================================
// TaskVersionIntegration
//=============================================================================

// TestTaskVersionIntegrationCRUDConformance verifies TaskVersionIntegration satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestTaskVersionIntegrationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*TaskVersionIntegration]{
		Table:  "task_version_integrations",
		Create: suite.NewTaskVersionIntegration,
		Update: func(_ *TaskVersionIntegration) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is task_version_id + integration_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestTaskVersionIntegrationCustomCRUD verifies TaskVersionIntegration DB roundtrip behavior.
func (s *modelSuite) TestTaskVersionIntegrationCustomCRUD() {
	testCompositeRoundTrip(s, "task_version_integrations", []string{"task_version_id", "integration_id"},
		func() *TaskVersionIntegration { return suite.NewTaskVersionIntegration() },
		func(row *TaskVersionIntegration) []sql.NamedArg {
			return []sql.NamedArg{
				sql.Named("task_version_id", row.TaskVersionID),
				sql.Named("integration_id", row.IntegrationID),
			}
		},
	)
}
