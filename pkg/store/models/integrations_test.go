package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	. "go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Integration
//=============================================================================

// TestIntegrationCRUDConformance verifies Integration satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestIntegrationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Integration]{
		Table:  "integrations",
		Create: suite.NewIntegration,
		Update: suite.UpdateIntegration,
	})
}

func TestIntegration_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		integration := &Integration{
			Name: "Test Integration",
		}
		integration.Prepare(tidal.Create)
		suite.AssertBaseModelPrepared(t, &integration.BaseModel, tidal.Create)
		require.Equal(t, "Test Integration", integration.Name)
		require.Equal(t, clienttype.StatusPending, integration.Status)
	})
	t.Run("Update", func(t *testing.T) {
		integration := &Integration{
			BaseModel: suite.MockBase,
			Name:      "Test Integration 2",
			Status:    clienttype.StatusConnected,
		}
		integration.Prepare(tidal.Update)
		suite.AssertBaseModelPrepared(t, &integration.BaseModel, tidal.Update)
		require.Equal(t, "Test Integration 2", integration.Name)
		require.Equal(t, clienttype.StatusConnected, integration.Status)
	})
}

//=============================================================================
// Category
//=============================================================================

// TestCategoryCRUDConformance verifies Category satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestCategoryCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Category]{
		Table:  "categories",
		Create: suite.NewCategory,
		Update: suite.UpdateCategory,
	})
}

func TestCategory_ValidateInvalid(t *testing.T) {
	t.Run("MissingName", func(t *testing.T) {
		category := &Category{}
		category.Prepare(tidal.Create)
		require.ErrorIs(t, category.Validate(tidal.Create), errors.ErrNotNull)
	})
}

//=============================================================================
// IntegrationCategory
//=============================================================================

// TestIntegrationCategoryCRUDConformance verifies IntegrationCategory satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestIntegrationCategoryCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*IntegrationCategory]{
		Table:  "integration_categories",
		Create: suite.NewIntegrationCategory,
		Update: func(_ *IntegrationCategory) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is integration_id + category_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}
