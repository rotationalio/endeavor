package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Agent
//=============================================================================

// TestAgentCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestAgentCRUDRoundTrip() {
	ctx := s.Context()

	agent := suite.NewAgent()
	require.NoError(s.T(), s.Store.CreateAgent(ctx, agent))
	require.False(s.T(), agent.ID.IsZero())

	rows, err := s.Store.ListAgents(ctx, filter.Where("id", filter.Eq, agent.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), agent.ID, rows[0].ID)
	require.Equal(s.T(), agent.Name, rows[0].Name)
	require.Equal(s.T(), agent.Slug, rows[0].Slug)

	retrieved, err := s.Store.RetrieveAgent(ctx, agent.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), agent.Name, retrieved.Name)

	suite.UpdateAgent(retrieved)
	require.NoError(s.T(), s.Store.UpdateAgent(ctx, retrieved))

	updated, err := s.Store.RetrieveAgent(ctx, agent.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Name, updated.Name)

	require.NoError(s.T(), s.Store.DeleteAgent(ctx, agent.ID))

	_, err = s.Store.RetrieveAgent(ctx, agent.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// Confirms a BAO supplied with an agent is persisted and linked in the same operation.
func (s *storeSuite) TestAgentWithBAO() {
	ctx := s.Context()
	t := s.T()

	agent := suite.NewAgent()
	agent.BAO = suite.NewBAO()
	require.NoError(t, s.Store.CreateAgent(ctx, agent))
	require.True(t, agent.BAOID.Valid)
	require.True(t, agent.BAO.AgentID.Valid)
	require.Equal(t, agent.ID, agent.BAO.AgentID.ULID)

	created, err := s.Store.RetrieveAgent(ctx, agent.ID)
	require.NoError(t, err)
	require.NotNil(t, created.BAO)
	require.Equal(t, agent.BAO.Objectives, created.BAO.Objectives)
	require.True(t, created.BAO.KPIs.Valid)
	require.JSONEq(t, string(agent.BAO.KPIs.JSONB), string(created.BAO.KPIs.JSONB))
	require.Equal(t, agent.BAO.EndUsers, created.BAO.EndUsers)
	require.True(t, created.BAO.Sponsor.Valid)
	require.JSONEq(t, string(agent.BAO.Sponsor.JSONB), string(created.BAO.Sponsor.JSONB))
}

// TestAgentIDMethods verifies Exists, Retrieve, and Delete accept id or slug
// identifiers and return errors for invalid types.
func (s *storeSuite) TestAgentIDMethods() {
	ctx := s.Context()
	t := s.T()
	bad := 42

	s.Run("exists by id", func() {
		id, err := s.Store.AgentExists(ctx, suite.AgentID)
		require.NoError(t, err)
		require.Equal(t, suite.AgentID, id)
	})

	s.Run("exists by slug", func() {
		id, err := s.Store.AgentExists(ctx, "fixture-agent")
		require.NoError(t, err)
		require.Equal(t, suite.AgentID, id)
	})

	s.Run("retrieve by id", func() {
		agent, err := s.Store.RetrieveAgent(ctx, suite.AgentID)
		require.NoError(t, err)
		require.Equal(t, suite.AgentID, agent.ID)
	})

	s.Run("retrieve by slug", func() {
		agent, err := s.Store.RetrieveAgent(ctx, "fixture-agent")
		require.NoError(t, err)
		require.Equal(t, suite.AgentID, agent.ID)
	})

	s.Run("exists not found", func() {
		_, err := s.Store.AgentExists(ctx, "no-such-agent-slug")
		require.ErrorIs(t, err, tidal.ErrNotFound)
	})

	s.Run("invalid identifier exists", func() {
		_, err := s.Store.AgentExists(ctx, bad)
		require.ErrorIs(t, err, errors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier retrieve", func() {
		_, err := s.Store.RetrieveAgent(ctx, bad)
		require.ErrorIs(t, err, errors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier delete", func() {
		require.ErrorIs(t, s.Store.DeleteAgent(ctx, bad), errors.ErrInvalidIdentifier)
	})
}

// TestAgentSlugUniqueness verifies slug assignment and global uniqueness.
func (s *storeSuite) TestAgentSlugUniqueness() {
	ctx := s.Context()
	require := s.Require()

	s.Run("assigns unique slug from name", func() {
		agent := suite.NewAgent()
		agent.Name = "Fixture Agent"
		agent.Slug = ""
		require.NoError(s.Store.CreateAgent(ctx, agent))
		require.NotEqual("fixture-agent", agent.Slug)
		require.Regexp("^fixture-agent-[a-zA-Z]{4}$", agent.Slug)
	})

	s.Run("assigns unique slug when duplicated", func() {
		agent := suite.NewAgent()
		agent.Name = "Different Agent Name"
		agent.Slug = "fixture-agent"
		require.NoError(s.Store.CreateAgent(ctx, agent))
		require.NotEqual("fixture-agent", agent.Slug)
		require.Regexp("^fixture-agent-[a-zA-Z]{4}$", agent.Slug)
	})
}

// TestAgentDeleteRestricted verifies an agent cannot be deleted when one of its
// tasks is referenced by a Release.
func (s *storeSuite) TestAgentDeleteRestricted() {
	ctx := s.Context()
	require.ErrorIs(s.T(), s.Store.DeleteAgent(ctx, suite.AgentID), errors.TidalErrDeleteRestricted)

	_, err := s.Store.RetrieveTask(ctx, suite.TaskID)
	require.NoError(s.T(), err)
	_, err = s.Store.RetrieveRelease(ctx, suite.ReleaseID)
	require.NoError(s.T(), err)
}

func (s *storeSuite) TestAgentInfo() {
	ctx := s.Context()
	t := s.T()

	// Create usage for the agent
	usage := suite.NewUsage()
	require.NoError(t, s.Store.CreateUsage(ctx, usage))

	// Create agent with usage
	agent := suite.NewAgent()
	agent.UsageID = ulid.NullULID{ULID: usage.ID, Valid: true}
	require.NoError(t, s.Store.CreateAgent(ctx, agent))

	// Create tasks for the agent
	task := suite.NewTask()
	task.AgentID = agent.ID
	require.NoError(t, s.Store.CreateTask(ctx, task))

	task = suite.NewTask()
	task.AgentID = agent.ID
	task.Status = enum.TaskStateDeployed
	require.NoError(t, s.Store.CreateTask(ctx, task))

	// Ensure agent fields are populated
	retrieved, err := s.Store.RetrieveAgent(ctx, agent.ID)
	require.NoError(t, err)
	require.Equal(t, agent.ID, retrieved.ID)
	require.Equal(t, agent.Name, retrieved.Name)
	require.Equal(t, agent.Slug, retrieved.Slug)

	// AgentInfo should be populated
	require.Equal(t, int64(2), retrieved.Info.TaskCount.Int64)
	require.Equal(t, int64(1), retrieved.Info.DeployedTaskCount.Int64)
	require.Equal(t, usage.TotalTokens.Total(), retrieved.Info.TokenCount.Int64)
	require.Equal(t, usage.APICost.Total(), retrieved.Info.TotalCost.Float64)
}
