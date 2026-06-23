package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// BAO
//=============================================================================

// TestBAOCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestBAOCRUDRoundTrip() {
	ctx := s.Context()

	bao := suite.NewBAO()
	require.NoError(s.T(), s.Store.CreateBAO(ctx, bao))
	require.False(s.T(), bao.ID.IsZero())

	rows, err := s.Store.ListBAOs(ctx, (&filter.Filter{}).Where("id", filter.Eq, bao.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualBAO(bao, rows[0]))

	retrieved, err := s.Store.RetrieveBAO(ctx, bao.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualBAO(bao, retrieved))

	suite.UpdateBAO(retrieved)
	require.NoError(s.T(), s.Store.UpdateBAO(ctx, retrieved))

	updated, err := s.Store.RetrieveBAO(ctx, bao.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualBAO(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteBAO(ctx, bao.ID))

	_, err = s.Store.RetrieveBAO(ctx, bao.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestBAOCreateValidation verifies create rejects invalid owner references.
func (s *storeSuite) TestBAOCreateValidation() {
	ctx := s.Context()
	t := s.T()

	s.Run("no owner", func() {
		require.ErrorIs(t, s.Store.CreateBAO(ctx, &models.BAO{Objectives: "no owner"}), errors.ErrBAOInvalidRef)
	})

	s.Run("multiple owners", func() {
		both := suite.NewBAO()
		both.TaskID = ulid.NullULID{ULID: suite.TaskID, Valid: true}
		require.ErrorIs(t, s.Store.CreateBAO(ctx, both), errors.ErrBAOInvalidRef)
	})

	s.Run("all owners", func() {
		all := suite.NewBAO()
		all.TaskID = ulid.NullULID{ULID: suite.TaskID, Valid: true}
		all.WorkflowID = ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true}
		require.ErrorIs(t, s.Store.CreateBAO(ctx, all), errors.ErrBAOInvalidRef)
	})

	s.Run("missing agent", func() {
		bao := &models.BAO{
			AgentID:    ulid.NullULID{ULID: ulid.MakeSecure(), Valid: true},
			Objectives: "orphan objective",
		}
		require.ErrorIs(t, s.Store.CreateBAO(ctx, bao), terrors.ErrMissingReference)
	})
}

// TestBAOUpdatePreservesOwner verifies owner foreign keys are not mutated on update.
func (s *storeSuite) TestBAOUpdatePreservesOwner() {
	ctx := s.Context()

	bao := suite.NewBAO()
	require.NoError(s.T(), s.Store.CreateBAO(ctx, bao))
	owner := bao.AgentID

	suite.UpdateBAO(bao)
	bao.AgentID = ulid.NullULID{ULID: suite.TaskID, Valid: true}
	require.NoError(s.T(), s.Store.UpdateBAO(ctx, bao))

	updated, err := s.Store.RetrieveBAO(ctx, bao.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), owner, updated.AgentID)
	require.False(s.T(), updated.TaskID.Valid)
}
