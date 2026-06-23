package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
)

//=============================================================================
// Environment
//=============================================================================

// TestEnvironmentCRUDConformance verifies Environment satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestEnvironmentCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Environment]{
		Table:  "environments",
		Create: suite.NewEnvironment,
		Update: suite.UpdateEnvironment,
	})
}

func TestEnvironment_ValidateInvalid(t *testing.T) {
	t.Run("MissingName", func(t *testing.T) {
		env := &Environment{ProviderID: suite.MockULID}
		env.Prepare(tidal.Create)
		require.ErrorIs(t, env.Validate(tidal.Create), errors.ErrNotNull)
	})
}
