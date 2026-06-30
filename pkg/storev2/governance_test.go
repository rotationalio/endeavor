package store_test

import (
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

func (s *storeSuite) TestModelGovernancePolicyCRUDRoundTrip() {
	ctx := s.Context()
	require := s.Require()

	policy := suite.NewModelGovernancePolicy()
	require.NoError(s.Store.CreateModelGovernancePolicy(ctx, policy))
	require.False(policy.ID.IsZero())

	rows, err := s.Store.ListModelGovernancePolicies(ctx, (&filter.Filter{}).Where("id", filter.Eq, policy.ID))
	require.NoError(err)
	require.Len(rows, 1)
	require.Equal(policy.ID, rows[0].ID)

	retrieved, err := s.Store.RetrieveModelGovernancePolicy(ctx, policy.ID)
	require.NoError(err)
	require.True(policy.Equal(retrieved))

	suite.UpdateModelGovernancePolicy(retrieved)
	require.NoError(s.Store.UpdateModelGovernancePolicy(ctx, retrieved))

	updated, err := s.Store.RetrieveModelGovernancePolicy(ctx, policy.ID)
	require.NoError(err)
	require.True(retrieved.Equal(updated))

	require.NoError(s.Store.DeleteModelGovernancePolicy(ctx, policy.ID))

	_, err = s.Store.RetrieveModelGovernancePolicy(ctx, policy.ID)
	require.ErrorIs(err, tidal.ErrNotFound)
}
