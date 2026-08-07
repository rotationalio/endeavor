package store_test

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

func (s *storeSuite) TestModelGovernancePolicyCRUDRoundTrip() {
	ctx := s.Context()
	require := s.Require()

	policy := suite.NewModelGovernancePolicy()
	require.NoError(s.Store.CreateModelGovernancePolicy(ctx, policy))
	require.False(policy.ID.IsZero())

	rows, err := s.Store.ListModelGovernancePolicies(ctx, filter.Where("id", filter.Eq, policy.ID))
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

func (s *storeSuite) TestModelRestrictionsRoundTrip() {
	ctx := s.Context()
	require := s.Require()

	model := suite.NewModel()
	require.NoError(s.Store.CreateModel(ctx, model))

	first := suite.NewModelGovernancePolicy()
	require.NoError(s.Store.CreateModelGovernancePolicy(ctx, first))

	second := suite.NewModelGovernancePolicy()
	second.Name = "No Commercial Use"
	require.NoError(s.Store.CreateModelGovernancePolicy(ctx, second))

	restrictions := s.listModelRestrictions(ctx, model.ID)
	require.Empty(restrictions)

	require.NoError(s.Store.RestrictModel(ctx, model.ID, first.ID))
	// RestrictModel is intentionally idempotent because the junction table has a
	// composite primary key and the insert uses ON CONFLICT DO NOTHING.
	require.NoError(s.Store.RestrictModel(ctx, model.ID, first.ID))
	require.NoError(s.Store.RestrictModel(ctx, model.ID, second.ID))

	restrictions = s.listModelRestrictions(ctx, model.ID)
	require.Len(restrictions, 2)
	require.Contains([]string{restrictions[0].Name, restrictions[1].Name}, first.Name)
	require.Contains([]string{restrictions[0].Name, restrictions[1].Name}, second.Name)

	require.NoError(s.Store.DeleteModelRestriction(ctx, model.ID, first.ID))
	restrictions = s.listModelRestrictions(ctx, model.ID)
	require.Len(restrictions, 1)
	require.Equal(second.ID, restrictions[0].ID)

	// Deleting a missing restriction is also a successful no-op.
	require.NoError(s.Store.DeleteModelRestriction(ctx, model.ID, first.ID))
	require.NoError(s.Store.DeleteModelRestriction(ctx, model.ID, second.ID))
	require.Empty(s.listModelRestrictions(ctx, model.ID))
}

func (s *storeSuite) listModelRestrictions(ctx context.Context, modelID ulid.ULID) []*models.ModelGovernancePolicy {
	s.T().Helper()

	var restrictions []*models.ModelGovernancePolicy
	s.Require().NoError(s.Store.WithReadOnly(ctx, func(tx *store.Txn) error {
		cursor, err := tx.ListModelRestrictions(modelID)
		if err != nil {
			return err
		}
		defer cursor.CloseRows()

		restrictions, err = cursor.List()
		return err
	}))
	return restrictions
}
