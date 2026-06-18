package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

// TODO: Add IntegrationCRUDConformance test
func TestIntegration_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		integration := &Integration{
			Name: "Test Integration",
		}
		integration.Prepare(tidal.Create)
		AssertBaseModelPrepared(t, &integration.BaseModel, tidal.Create)
		require.Equal(t, "Test Integration", integration.Name)
		require.Equal(t, enum.IntegrationStatusPending, integration.Status)
	})
	t.Run("Update", func(t *testing.T) {
		integration := &Integration{
			BaseModel: mvBase,
			Name:      "Test Integration 2",
			Status:    enum.IntegrationStatusConnected,
		}
		integration.Prepare(tidal.Update)
		AssertBaseModelPrepared(t, &integration.BaseModel, tidal.Update)
		require.Equal(t, "Test Integration 2", integration.Name)
		require.Equal(t, enum.IntegrationStatusConnected, integration.Status)
	})
}
