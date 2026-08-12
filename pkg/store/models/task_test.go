package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	tsuite "go.rtnl.ai/tidal/suite"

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
