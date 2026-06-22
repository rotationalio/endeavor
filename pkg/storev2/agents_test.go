package store_test

import (
	"github.com/stretchr/testify/require"
	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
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

	rows, err := s.Store.ListAgents(ctx, (&filter.Filter{}).Where("id", filter.Eq, agent.ID))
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
		require.ErrorIs(t, err, eerrors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier retrieve", func() {
		_, err := s.Store.RetrieveAgent(ctx, bad)
		require.ErrorIs(t, err, eerrors.ErrInvalidIdentifier)
	})

	s.Run("invalid identifier delete", func() {
		require.ErrorIs(t, s.Store.DeleteAgent(ctx, bad), eerrors.ErrInvalidIdentifier)
	})
}

// TestAgentSlugUniqueness verifies slug assignment and global uniqueness.
func (s *storeSuite) TestAgentSlugUniqueness() {
	ctx := s.Context()
	t := s.T()

	s.Run("assigns unique slug when base is taken", func() {
		agent := suite.NewAgent()
		agent.Name = "Fixture Agent"
		agent.Slug = ""
		require.NoError(t, s.Store.CreateAgent(ctx, agent))
		require.NotEqual(t, "fixture-agent", agent.Slug)
		require.Regexp(t, "^fixture-agent-[a-zA-Z]{4}$", agent.Slug)
	})

	s.Run("rejects duplicate slug", func() {
		dup := suite.NewAgent()
		dup.Slug = "fixture-agent"
		require.ErrorIs(t, s.Store.CreateAgent(ctx, dup), terrors.ErrAlreadyExists)
	})
}

// TestAgentDeleteRestricted verifies an agent referenced by a task cannot be deleted.
func (s *storeSuite) TestAgentDeleteRestricted() {
	require.ErrorIs(s.T(), s.Store.DeleteAgent(s.Context(), suite.AgentID), terrors.ErrDeleteRestricted)
}
