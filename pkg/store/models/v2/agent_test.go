package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models/v2"
)

func TestAgent_Scan(t *testing.T) {
	t.Run("List", ScanTest(
		List,
		[]any{mvULID, mvString, mvString, mvNullULID},
		&Agent{},
		&Agent{
			BaseModel: BaseModel{ID: mvULID},
			Name:      mvString,
			Slug:      mvString,
			BAOID:     mvNullULID,
		},
	))

	t.Run("Retrieve", ScanTest(
		Retrieve,
		[]any{mvULID, mvString, mvString, mvString, mvNullULID, mvCreated, mvModified, mvIntNull, mvIntNull, mvIntNull, mvFloatNull},
		&Agent{},
		&Agent{
			BaseModel:   BaseModel{ID: mvULID, Created: mvCreated, Modified: mvModified},
			Name:        mvString,
			Description: mvString,
			Slug:        mvString,
			BAOID:       mvNullULID,
			Info: &AgentInfo{
				TaskCount:         mvIntNull,
				DeployedTaskCount: mvIntNull,
				TokenCount:        mvIntNull,
				TotalCost:         mvFloatNull,
			},
		},
	))
}

func TestAgent_Prepare(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		t.Run("Create", func(t *testing.T) {
			agent := &Agent{
				Name: "Test Agent",
			}
			agent.Prepare(Create)

			AssertBaseModelPrepared(t, &agent.BaseModel, Create)
			require.Equal(t, "test-agent", agent.Slug)
			require.Nil(t, agent.BAO)
		})
		t.Run("Update", func(t *testing.T) {
			agent := &Agent{
				BaseModel: mvBase,
				Name:      "Test Agent",
			}
			agent.Prepare(Update)

			AssertBaseModelPrepared(t, &agent.BaseModel, Update)
			require.Equal(t, "test-agent", agent.Slug)
			require.Nil(t, agent.BAO)
		})
	})

	t.Run("EmptyBAO", func(t *testing.T) {
		t.Run("Create", func(t *testing.T) {
			agent := &Agent{
				Name: "Test Agent",
				BAO:  &BAO{},
			}

			agent.Prepare(Create)

			AssertBaseModelPrepared(t, &agent.BaseModel, Create)
			AssertBaseModelPrepared(t, &agent.BAO.BaseModel, Create)

			require.True(t, agent.BAOID.Valid, "BAO ID should be set")
			require.Equal(t, agent.BAO.ID, agent.BAOID.ULID, "BAO ID should be set correctly")
			require.True(t, agent.BAO.AgentID.Valid, "Agent ID should be set")
			require.Equal(t, agent.ID, agent.BAO.AgentID.ULID, "Agent ID should be set correctly")
		})

		t.Run("Update", func(t *testing.T) {
			agent := &Agent{
				BaseModel: mvBase,
				Name:      "Test Agent",
				BAO:       &BAO{},
			}
			agent.Prepare(Update)

			AssertBaseModelPrepared(t, &agent.BaseModel, Update)
			AssertBaseModelPrepared(t, &agent.BAO.BaseModel, Create)

			require.True(t, agent.BAOID.Valid, "BAO ID should be set")
			require.Equal(t, agent.BAO.ID, agent.BAOID.ULID, "BAO ID should be set correctly")
			require.True(t, agent.BAO.AgentID.Valid, "Agent ID should be set")
			require.Equal(t, agent.ID, agent.BAO.AgentID.ULID, "Agent ID should be set correctly")
		})
	})

	t.Run("ExistingBAO", func(t *testing.T) {
		t.Run("Create", func(t *testing.T) {
			agent := &Agent{
				Name: "Test Agent",
				BAO:  &BAO{BaseModel: mvBase},
			}
			agent.Prepare(Create)

			AssertBaseModelPrepared(t, &agent.BaseModel, Create)
			AssertBaseModelPrepared(t, &agent.BAO.BaseModel, Update)

			require.True(t, agent.BAOID.Valid, "BAO ID should be set")
			require.Equal(t, agent.BAO.ID, agent.BAOID.ULID, "BAO ID should be set correctly")
			require.True(t, agent.BAO.AgentID.Valid, "Agent ID should be set")
			require.Equal(t, agent.ID, agent.BAO.AgentID.ULID, "Agent ID should be set correctly")
		})

		t.Run("Update", func(t *testing.T) {
			agent := &Agent{
				BaseModel: mvBase,
				Name:      "Test Agent",
				BAO:       &BAO{BaseModel: mvBase},
			}
			agent.Prepare(Update)

			AssertBaseModelPrepared(t, &agent.BaseModel, Update)
			AssertBaseModelPrepared(t, &agent.BAO.BaseModel, Update)

			require.True(t, agent.BAOID.Valid, "BAO ID should be set")
			require.Equal(t, agent.BAO.ID, agent.BAOID.ULID, "BAO ID should be set correctly")
			require.True(t, agent.BAO.AgentID.Valid, "Agent ID should be set")
			require.Equal(t, agent.ID, agent.BAO.AgentID.ULID, "Agent ID should be set correctly")
		})
	})
}

func TestAgent_Validate(t *testing.T) {

	t.Run("Valid", func(t *testing.T) {
		testCases := []struct {
			agent     *Agent
			operation Operation
		}{
			{
				agent:     &Agent{Name: "Test Agent"},
				operation: Create,
			},
			{
				agent:     &Agent{Name: "Test Agent", Slug: "foo-bar"},
				operation: Create,
			},
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{}},
				operation: Create,
			},
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{BaseModel: mvBase}},
				operation: Create,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent"},
				operation: Update,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", Slug: "foo-bar"},
				operation: Update,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", BAO: &BAO{}},
				operation: Update,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, AgentID: mvNullULID}, BAOID: mvNullULID},
				operation: Update,
			},
		}

		for i, tc := range testCases {
			tc.agent.Prepare(tc.operation)
			err := tc.agent.Validate(tc.operation)
			require.NoError(t, err, "should be able to validate agent: test case %d", i)
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		testCases := []struct {
			agent     *Agent
			operation Operation
			err       error
		}{
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, AgentID: mvNullULID}},
				operation: Create,
				err:       errors.ErrBAOAssociation,
			},
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, TaskID: mvNullULID}, BAOID: mvNullULID},
				operation: Create,
				err:       errors.ErrBAOAgentReference,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, AgentID: mvNullULID, TaskID: mvNullULID}, BAOID: mvNullULID},
				operation: Update,
				err:       errors.ErrBAOInvalidRef,
			},
		}

		for i, tc := range testCases {
			tc.agent.Prepare(tc.operation)
			err := tc.agent.Validate(tc.operation)
			require.ErrorIs(t, err, tc.err, "should be able to validate agent: test case %d", i)
		}
	})
}
