package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// MCPPrompt
//=============================================================================

// TestMCPPromptCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestMCPPromptCRUDRoundTrip() {
	ctx := s.Context()

	prompt := suite.NewMCPPrompt()
	require.NoError(s.T(), s.Store.CreateMCPPrompt(ctx, prompt))
	require.False(s.T(), prompt.ID.IsZero())

	rows, err := s.Store.ListMCPPrompts(ctx, (&filter.Filter{}).Where("id", filter.Eq, prompt.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMCPPrompt(prompt, rows[0]))

	retrieved, err := s.Store.RetrieveMCPPrompt(ctx, prompt.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMCPPrompt(prompt, retrieved))

	suite.UpdateMCPPrompt(retrieved)
	require.NoError(s.T(), s.Store.UpdateMCPPrompt(ctx, retrieved))

	updated, err := s.Store.RetrieveMCPPrompt(ctx, prompt.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualMCPPrompt(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteMCPPrompt(ctx, prompt.ID))

	_, err = s.Store.RetrieveMCPPrompt(ctx, prompt.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestMCPPromptMissingIntegration verifies create rejects a missing integration reference.
func (s *storeSuite) TestMCPPromptMissingIntegration() {
	prompt := suite.NewMCPPrompt()
	prompt.IntegrationID = ulid.MakeSecure()
	require.ErrorIs(s.T(), s.Store.CreateMCPPrompt(s.Context(), prompt), terrors.ErrMissingReference)
}

// TestMCPPromptListByIntegration verifies list filters by integration_id.
func (s *storeSuite) TestMCPPromptListByIntegration() {
	ctx := s.Context()

	prompt := suite.NewMCPPrompt()
	require.NoError(s.T(), s.Store.CreateMCPPrompt(ctx, prompt))

	rows, err := s.Store.ListMCPPrompts(ctx, (&filter.Filter{}).
		Where("integration_id", filter.Eq, suite.IntegrationID).
		Where("id", filter.Eq, prompt.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualMCPPrompt(prompt, rows[0]))
}

// TestMCPPromptUpdatePreservesIntegrationID verifies update does not mutate integration_id.
func (s *storeSuite) TestMCPPromptUpdatePreservesIntegrationID() {
	ctx := s.Context()

	prompt := suite.NewMCPPrompt()
	require.NoError(s.T(), s.Store.CreateMCPPrompt(ctx, prompt))

	retrieved, err := s.Store.RetrieveMCPPrompt(ctx, prompt.ID)
	require.NoError(s.T(), err)

	retrieved.IntegrationID = ulid.MakeSecure()
	suite.UpdateMCPPrompt(retrieved)
	require.NoError(s.T(), s.Store.UpdateMCPPrompt(ctx, retrieved))

	updated, err := s.Store.RetrieveMCPPrompt(ctx, prompt.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), suite.IntegrationID, updated.IntegrationID)
}

// TestMCPPromptDeleteRestricted verifies a prompt referenced by experiment_prompts cannot be deleted.
// TODO: implement when ExperimentPrompt store can attach prompt_id before delete attempt.
func (s *storeSuite) TestMCPPromptDeleteRestricted() {
	s.T().Skip("TODO: needs ExperimentPrompt store to attach prompt_id before delete attempt")
}
