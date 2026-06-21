package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestAgentCRUDConformance verifies Agent satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestAgentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Agent]{
		Table:  "agents",
		Create: createConformanceAgent,
		Update: updateConformanceAgent,
		// BAOID snake-cases to baoid, not bao_id.
		FieldMap: map[string]string{"bao_id": "BAOID"},
	})
}

func TestAgent_Prepare(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		t.Run("Create", func(t *testing.T) {
			agent := &Agent{
				Name: "Test Agent",
			}
			agent.Prepare(tidal.Create)

			assertBaseModelPrepared(t, &agent.BaseModel, tidal.Create)
			require.Equal(t, "test-agent", agent.Slug)
			require.Nil(t, agent.BAO)
		})
		t.Run("Update", func(t *testing.T) {
			agent := &Agent{
				BaseModel: mvBase,
				Name:      "Test Agent",
			}
			agent.Prepare(tidal.Update)

			assertBaseModelPrepared(t, &agent.BaseModel, tidal.Update)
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

			agent.Prepare(tidal.Create)

			assertBaseModelPrepared(t, &agent.BaseModel, tidal.Create)
			assertBaseModelPrepared(t, &agent.BAO.BaseModel, tidal.Create)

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
			agent.Prepare(tidal.Update)

			assertBaseModelPrepared(t, &agent.BaseModel, tidal.Update)
			assertBaseModelPrepared(t, &agent.BAO.BaseModel, tidal.Create)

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
			agent.Prepare(tidal.Create)

			assertBaseModelPrepared(t, &agent.BaseModel, tidal.Create)
			assertBaseModelPrepared(t, &agent.BAO.BaseModel, tidal.Update)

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
			agent.Prepare(tidal.Update)

			assertBaseModelPrepared(t, &agent.BaseModel, tidal.Update)
			assertBaseModelPrepared(t, &agent.BAO.BaseModel, tidal.Update)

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
			operation tidal.Operation
		}{
			{
				agent:     &Agent{Name: "Test Agent"},
				operation: tidal.Create,
			},
			{
				agent:     &Agent{Name: "Test Agent", Slug: "foo-bar"},
				operation: tidal.Create,
			},
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{}},
				operation: tidal.Create,
			},
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{BaseModel: mvBase}},
				operation: tidal.Create,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent"},
				operation: tidal.Update,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", Slug: "foo-bar"},
				operation: tidal.Update,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", BAO: &BAO{}},
				operation: tidal.Update,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, AgentID: mvNullULID}, BAOID: mvNullULID},
				operation: tidal.Update,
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
			operation tidal.Operation
			err       error
		}{
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, AgentID: mvNullULID}},
				operation: tidal.Create,
				err:       errors.ErrBAOAssociation,
			},
			{
				agent:     &Agent{Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, TaskID: mvNullULID}, BAOID: mvNullULID},
				operation: tidal.Create,
				err:       errors.ErrBAOAgentReference,
			},
			{
				agent:     &Agent{BaseModel: mvBase, Name: "Test Agent", BAO: &BAO{BaseModel: mvBase, AgentID: mvNullULID, TaskID: mvNullULID}, BAOID: mvNullULID},
				operation: tidal.Update,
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

//=============================================================================
// Helpers
//=============================================================================

func createConformanceAgent() *Agent {
	return &Agent{
		Name:        "Conformance Agent",
		Description: "Conformance agent description",
		UsageID:     ulid.NullULID{},
	}
}

func updateConformanceAgent(a *Agent) {
	a.Name = "Updated Conformance Agent"
	a.Description = "Updated conformance agent description"
	a.Slug = "updated-conformance-agent"
}
