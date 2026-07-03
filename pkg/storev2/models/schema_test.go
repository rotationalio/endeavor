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
// Schema
//=============================================================================

// TestSchemaCRUDConformance verifies Schema satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestSchemaCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Schema]{
		Table:  "schemas",
		Create: suite.NewSchema,
		Update: suite.UpdateSchema,
	})
}

func TestSchema_ValidateInvalid(t *testing.T) {
	t.Run("MissingMimeType", func(t *testing.T) {
		schema := &Schema{
			Name:    "Invalid Schema",
			Version: "1.0.0",
		}
		schema.Prepare(tidal.Create)
		require.ErrorIs(t, schema.Validate(tidal.Create), errors.ErrNotNull)
	})

	t.Run("MissingVersion", func(t *testing.T) {
		schema := &Schema{
			Name:     "Invalid Schema",
			MimeType: "application/json",
		}
		schema.Prepare(tidal.Create)
		require.ErrorIs(t, schema.Validate(tidal.Create), errors.ErrNotNull)
	})
}

func TestSchema_Prepare(t *testing.T) {
	schema := &Schema{Name: "Schema With Spaces"}
	schema.Prepare(tidal.Create)
	require.Equal(t, "schema-with-spaces", schema.Slug)
}
