package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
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

	rows, err := s.Store.ListLicenses(ctx, filter.Where("id", filter.Eq, license.ID))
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
	require := s.Require()

	first := suite.NewLicense()
	first.Name = "Fixture License"
	first.Slug = ""
	require.NoError(s.Store.CreateLicense(ctx, first))

	dup := suite.NewLicense()
	dup.Name = "Different License Name"
	dup.Slug = first.Slug
	require.NoError(s.Store.CreateLicense(ctx, dup))
	require.NotEqual(first.Slug, dup.Slug)
	require.Regexp("^fixture-license-[a-zA-Z]{4}$", dup.Slug)
}
