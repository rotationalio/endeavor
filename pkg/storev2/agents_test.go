package store_test

import (
	"github.com/stretchr/testify/require"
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

// TestAgentRetrieveBySlug verifies retrieve by fixture slug through Store.
func (s *storeSuite) TestAgentRetrieveBySlug() {
	agent, err := s.Store.RetrieveAgent(s.Context(), "fixture-agent")
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.AgentID, agent.ID)
}

// TestAgentExists verifies AgentExists by id and slug.
func (s *storeSuite) TestAgentExists() {
	ctx := s.Context()

	id, err := s.Store.AgentExists(ctx, suite.AgentID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.AgentID, id)

	id, err = s.Store.AgentExists(ctx, "fixture-agent")
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.AgentID, id)
}

// TestAgentExistsNotFound verifies AgentExists returns not found for a missing slug.
func (s *storeSuite) TestAgentExistsNotFound() {
	_, err := s.Store.AgentExists(s.Context(), "no-such-agent-slug")
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestAgentCreateUniqueSlug verifies create assigns a distinct slug when the base
// slug from name is already taken.
func (s *storeSuite) TestAgentCreateUniqueSlug() {
	ctx := s.Context()

	agent := suite.NewAgent()
	agent.Name = "Fixture Agent"
	agent.Slug = ""
	require.NoError(s.T(), s.Store.CreateAgent(ctx, agent))
	require.NotEqual(s.T(), "fixture-agent", agent.Slug)
	require.Regexp(s.T(), "^fixture-agent-[a-zA-Z]{4}$", agent.Slug)
}

// TestAgentDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestAgentDuplicateSlug() {
	ctx := s.Context()

	dup := suite.NewAgent()
	dup.Slug = "fixture-agent"
	require.ErrorIs(s.T(), s.Store.CreateAgent(ctx, dup), terrors.ErrAlreadyExists)
}

// TestAgentDeleteRestricted verifies an agent referenced by a task cannot be deleted.
func (s *storeSuite) TestAgentDeleteRestricted() {
	require.ErrorIs(s.T(), s.Store.DeleteAgent(s.Context(), suite.AgentID), terrors.ErrDeleteRestricted)
}
