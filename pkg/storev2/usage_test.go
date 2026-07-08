package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Usage
//=============================================================================

// TestUsageCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestUsageCRUDRoundTrip() {
	ctx := s.Context()

	usage := suite.NewUsage()
	require.NoError(s.T(), s.Store.CreateUsage(ctx, usage))
	require.False(s.T(), usage.ID.IsZero())

	rows, err := s.Store.ListUsages(ctx, (&filter.Filter{}).Where("id", filter.Eq, usage.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), usage.Equal(rows[0]))

	retrieved, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), usage.Equal(retrieved))

	suite.UpdateUsage(retrieved)
	require.NoError(s.T(), s.Store.UpdateUsage(ctx, retrieved))

	updated, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Equal(updated))

	require.NoError(s.T(), s.Store.DeleteUsage(ctx, usage.ID))

	_, err = s.Store.RetrieveUsage(ctx, usage.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// Test usage aggregation through the provider specific store methods.
func (s *storeSuite) TestAggregateUsage() {
	if _, ok := s.Provider.(*tsuite.SQLiteProvider); ok {
		s.T().Skip("Aggregate usage is not yet implemented for SQLite")
		return
	}

	ctx := s.Context()

	usage := suite.NewUsage()
	require.NoError(s.T(), s.Store.CreateUsage(ctx, usage))
	require.False(s.T(), usage.ID.IsZero())

	agg := suite.NewUsage()
	agg.ID = usage.ID
	require.NoError(s.T(), s.Store.AggregateUsage(ctx, agg))

	aggregated, err := s.Store.RetrieveUsage(ctx, usage.ID)
	require.NoError(s.T(), err)
	require.Greater(s.T(), aggregated.Invocations.Total(), usage.Invocations.Total())
	require.Greater(s.T(), aggregated.Latency.Total(), usage.Latency.Total())
	require.Greater(s.T(), aggregated.InputTokens.Total(), usage.InputTokens.Total())
	require.Greater(s.T(), aggregated.OutputTokens.Total(), usage.OutputTokens.Total())
	require.Greater(s.T(), aggregated.TotalTokens.Total(), usage.TotalTokens.Total())
	require.Greater(s.T(), aggregated.APICost.Total(), usage.APICost.Total())
	require.Greater(s.T(), aggregated.EnergyCost.Total(), usage.EnergyCost.Total())
}

// Test record usage through the provider specific store methods.
func (s *storeSuite) TestRecordUsage() {
	if _, ok := s.Provider.(*tsuite.SQLiteProvider); ok {
		s.T().Skip("Record usage is not yet implemented for SQLite")
		return
	}

	ctx := s.Context()

	usage := suite.NewUsage()
	require.NoError(s.T(), s.Store.CreateUsage(ctx, usage))
	require.False(s.T(), usage.ID.IsZero())

	taskVersion := suite.NewTaskVersion()
	taskVersion.UsageID = ulid.NullULID{ULID: usage.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateTaskVersion(ctx, taskVersion))
	require.False(s.T(), taskVersion.ID.IsZero())

	generation := suite.NewGeneration()
	generation.TaskVersionID = ulid.NullULID{ULID: taskVersion.ID, Valid: true}
	require.NoError(s.T(), s.Store.CreateGeneration(ctx, generation))
	require.False(s.T(), generation.ID.IsZero())

	require.NoError(s.T(), s.Store.RecordUsage(ctx, generation))

	// Get the usage ID from the task version
	taskVersion, err := s.Store.RetrieveTaskVersion(ctx, generation.TaskVersionID.ULID)
	require.NoError(s.T(), err)
	require.False(s.T(), taskVersion.UsageID.ULID.IsZero())

	// Verify the usage was recorded
	recorded, err := s.Store.RetrieveUsage(ctx, taskVersion.UsageID.ULID)
	require.NoError(s.T(), err)
	require.NotZero(s.T(), recorded.Invocations.Total())
	require.NotZero(s.T(), recorded.Latency.Total())
	require.NotZero(s.T(), recorded.InputTokens.Total())
	require.NotZero(s.T(), recorded.OutputTokens.Total())
	require.NotZero(s.T(), recorded.TotalTokens.Total())
	require.NotZero(s.T(), recorded.APICost.Total())
	require.NotZero(s.T(), recorded.EnergyCost.Total())
}
