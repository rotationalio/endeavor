package store_test

import (
	"database/sql"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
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
	require.True(s.T(), user.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveUser(ctx, sql.Named("id", user.ID))
	require.NoError(s.T(), err)
	require.True(s.T(), user.Equal(retrieved))

	suite.UpdateUser(retrieved)
	require.NoError(s.T(), s.Store.UpdateUser(ctx, retrieved))

	updated, err := s.Store.RetrieveUser(ctx, sql.Named("id", user.ID))
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteUser(ctx, sql.Named("id", user.ID)))

	_, err = s.Store.RetrieveUser(ctx, sql.Named("id", user.ID))
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestUserDuplicateEmail verifies email uniqueness is enforced.
func (s *storeSuite) TestUserDuplicateEmail() {
	ctx := s.Context()

	dup := suite.NewUser()
	dup.Email = "fixture-user-a@example.com"
	require.ErrorIs(s.T(), s.Store.CreateUser(ctx, dup), terrors.ErrAlreadyExists)
}

// Ensure that CreateUserAsIs creates a user as-is, with no prep or validation.
func (s *storeSuite) TestUserCreateAsIs() {
	user := suite.NewUser()
	expID := ulid.MakeSecure()
	expTime := fields.TimeNow()
	user.ID = expID
	user.Created = expTime
	user.Modified = expTime

	require.NoError(s.T(), s.Store.CreateUserAsIs(s.Context(), user))
	require.Equal(s.T(), expID, user.ID)
	require.Equal(s.T(), expTime, user.Created)
	require.Equal(s.T(), expTime, user.Modified)
}
