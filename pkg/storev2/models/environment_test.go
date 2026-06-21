package models_test

import (
	"database/sql"
	"testing"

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
		Create: createConformanceEnvironment,
		Update: updateConformanceEnvironment,
	})
}

func TestEnvironment_ValidateInvalid(t *testing.T) {
	t.Run("MissingName", func(t *testing.T) {
		env := &Environment{ProviderID: mvULID}
		env.Prepare(tidal.Create)
		require.ErrorIs(t, env.Validate(tidal.Create), errors.ErrNotNull)
	})
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceEnvironment() *Environment {
	return &Environment{
		Name:        "Conformance Environment",
		Description: sql.NullString{String: "Conformance environment description", Valid: true},
		Version:     sql.NullString{String: "1.0.0", Valid: true},
		Region:      sql.NullInt16{Int16: 1, Valid: true},
		ProviderID:  fxProviderID,
	}
}

func updateConformanceEnvironment(e *Environment) {
	e.Name = "Updated Conformance Environment"
	e.Slug = "updated-conformance-environment"
	e.Description = sql.NullString{String: "Updated conformance environment description", Valid: true}
	e.Version = sql.NullString{String: "2.0.0", Valid: true}
	e.Region = sql.NullInt16{Int16: 2, Valid: true}
}
