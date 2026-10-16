package requisition_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/requisition"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

// TestTestCaseRequisitionValidate verifies export filter validation rules.
func TestTestCaseRequisitionValidate(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		var req *requisition.TestCaseRequisition
		require.NoError(t, req.Validate())
	})

	t.Run("task slug", func(t *testing.T) {
		require.NoError(t, (&requisition.TestCaseRequisition{Task: "fixture-task"}).Validate())
	})

	t.Run("task ulid", func(t *testing.T) {
		require.NoError(t, (&requisition.TestCaseRequisition{Task: storesuite.TaskID.String()}).Validate())
	})

	t.Run("agent slug", func(t *testing.T) {
		require.NoError(t, (&requisition.TestCaseRequisition{Agent: "fixture-agent"}).Validate())
	})

	t.Run("agent ulid", func(t *testing.T) {
		require.NoError(t, (&requisition.TestCaseRequisition{Agent: storesuite.AgentID.String()}).Validate())
	})

	t.Run("experiment slug", func(t *testing.T) {
		require.NoError(t, (&requisition.TestCaseRequisition{Experiment: "fixture-experiment"}).Validate())
	})

	t.Run("experiment ulid", func(t *testing.T) {
		require.NoError(t, (&requisition.TestCaseRequisition{Experiment: storesuite.ExperimentID.String()}).Validate())
	})

	t.Run("test case ids", func(t *testing.T) {
		require.NoError(t, (&requisition.TestCaseRequisition{TestCases: []ulid.ULID{storesuite.TaskID}}).Validate())
	})

	t.Run("trims whitespace", func(t *testing.T) {
		req := &requisition.TestCaseRequisition{Task: "  fixture-task  "}
		require.NoError(t, req.Validate())
		require.Equal(t, "fixture-task", req.Task)
	})

	t.Run("no filter", func(t *testing.T) {
		validation.RequireValidationFields(t, (&requisition.TestCaseRequisition{}).Validate(),
			"agent, task, experiment, or testcases")
	})

	t.Run("multiple filters", func(t *testing.T) {
		validation.RequireValidationFields(t, (&requisition.TestCaseRequisition{
			Task:  "fixture-task",
			Agent: "fixture-agent",
		}).Validate(), "agent, task, experiment, or testcases")
	})

	t.Run("invalid agent", func(t *testing.T) {
		validation.RequireValidationFields(t, (&requisition.TestCaseRequisition{
			Agent: "not a valid slug!!!",
		}).Validate(), "agent")
	})

	t.Run("invalid task", func(t *testing.T) {
		validation.RequireValidationFields(t, (&requisition.TestCaseRequisition{
			Task: "not a valid slug!!!",
		}).Validate(), "task")
	})

	t.Run("invalid experiment", func(t *testing.T) {
		validation.RequireValidationFields(t, (&requisition.TestCaseRequisition{
			Experiment: "not a valid slug!!!",
		}).Validate(), "experiment")
	})
}
