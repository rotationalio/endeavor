package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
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

// NewTaskTestCase returns a task test case association for conformance tests.
func NewTaskTestCase() *models.TaskTestCase {
	return &models.TaskTestCase{
		TaskID:     TaskID,
		TestCaseID: TestCaseID,
	}
}
