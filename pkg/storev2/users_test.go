package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// User
//=============================================================================

// TestUserCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestUserCRUDRoundTrip() {
	ctx := s.Context()

	user := suite.NewUser()
	require.NoError(s.T(), s.Store.CreateUser(ctx, user))
	require.False(s.T(), user.ID.IsZero())

	rows, err := s.Store.ListUsers(ctx, (&filter.Filter{}).Where("id", filter.Eq, user.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualUser(user, rows[0]))

	retrieved, err := s.Store.RetrieveUser(ctx, user.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualUser(user, retrieved))

	suite.UpdateUser(retrieved)
	require.NoError(s.T(), s.Store.UpdateUser(ctx, retrieved))

	updated, err := s.Store.RetrieveUser(ctx, user.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualUser(retrieved, updated))

	require.NoError(s.T(), s.Store.DeleteUser(ctx, user.ID))

	_, err = s.Store.RetrieveUser(ctx, user.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestUserDuplicateEmail verifies email uniqueness is enforced.
func (s *storeSuite) TestUserDuplicateEmail() {
	ctx := s.Context()

	dup := suite.NewUser()
	dup.Email = "fixture-user-a@example.com"
	require.ErrorIs(s.T(), s.Store.CreateUser(ctx, dup), terrors.ErrAlreadyExists)
}
