package store_test

import (
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
)

//=============================================================================
// OperationMetrics
//=============================================================================

func (s *storeSuite) TestOperationMetrics() {
	ctx := s.Context()

	// Retrieve the operation metrics
	metrics, err := s.Store.RetrieveOperationMetrics(ctx)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), metrics)

	// Verify the operation metrics with the base fixture rows
	require.Equal(s.T(), int64(1), metrics.AgentCount.Int64)
	require.Equal(s.T(), int64(2), metrics.TeamMemberCount.Int64)
	require.Equal(s.T(), int64(1), metrics.GenerationCount.Int64)
	require.Equal(s.T(), float64(0), metrics.APICost.Total())

	// Update the usage metrics
	usage := &models.Usage{
		BaseModel: tidal.BaseModel{
			ID: config.GlobalUsageMetricsID,
		},
	}
	usage.APICost.Update(100.0)
	require.NoError(s.T(), s.Store.UpsertUsage(ctx, usage))

	// Retrieve the operation metrics with the updated usage metrics
	metrics, err = s.Store.RetrieveOperationMetrics(ctx)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), metrics)

	// Verify the operation metrics
	require.Equal(s.T(), int64(1), metrics.AgentCount.Int64)
	require.Equal(s.T(), int64(2), metrics.TeamMemberCount.Int64)
	require.Equal(s.T(), int64(1), metrics.GenerationCount.Int64)
	require.Equal(s.T(), float64(100.0), metrics.APICost.Total())
}
