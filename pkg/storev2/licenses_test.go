package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	terrors "go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/tidal/filter"
)

//=============================================================================
// License
//=============================================================================

// TestLicenseCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestLicenseCRUDRoundTrip() {
	ctx := s.Context()

	license := suite.NewLicense()
	require.NoError(s.T(), s.Store.CreateLicense(ctx, license))
	require.False(s.T(), license.ID.IsZero())

	rows, err := s.Store.ListLicenses(ctx, (&filter.Filter{}).Where("id", filter.Eq, license.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), license.Name, rows[0].Name)
	require.Equal(s.T(), license.Slug, rows[0].Slug)

	retrieved, err := s.Store.RetrieveLicense(ctx, license.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), license.Name, retrieved.Name)

	suite.UpdateLicense(retrieved)
	require.NoError(s.T(), s.Store.UpdateLicense(ctx, retrieved))

	updated, err := s.Store.RetrieveLicense(ctx, license.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), retrieved.Name, updated.Name)

	require.NoError(s.T(), s.Store.DeleteLicense(ctx, license.ID))

	_, err = s.Store.RetrieveLicense(ctx, license.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestLicenseDuplicateSlug verifies global slug uniqueness is enforced.
func (s *storeSuite) TestLicenseDuplicateSlug() {
	ctx := s.Context()

	first := suite.NewLicense()
	require.NoError(s.T(), s.Store.CreateLicense(ctx, first))

	dup := suite.NewLicense()
	dup.Slug = first.Slug
	require.ErrorIs(s.T(), s.Store.CreateLicense(ctx, dup), terrors.ErrAlreadyExists)
}
