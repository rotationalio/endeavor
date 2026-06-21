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
// Schema
//=============================================================================

// TestSchemaCRUDConformance verifies Schema satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestSchemaCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Schema]{
		Table:  "schemas",
		Create: createConformanceSchema,
		Update: updateConformanceSchema,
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

//=============================================================================
// Helpers
//=============================================================================

func createConformanceSchema() *Schema {
	return &Schema{
		Name:        "Conformance Schema",
		Description: sql.NullString{String: "Conformance schema description", Valid: true},
		Strict:      sql.NullBool{Bool: true, Valid: true},
		MimeType:    "application/json",
		Version:     "1.0.0",
		URI:         sql.NullString{String: "https://example.com/schema.json", Valid: true},
		Data:        sql.NullString{String: `{"type":"object"}`, Valid: true},
	}
}

func updateConformanceSchema(s *Schema) {
	s.Name = "Updated Conformance Schema"
	s.Slug = "updated-conformance-schema"
	s.Description = sql.NullString{String: "Updated conformance schema description", Valid: true}
	s.Strict = sql.NullBool{Bool: false, Valid: true}
	s.MimeType = "application/xml"
	s.Version = "2.0.0"
	s.URI = sql.NullString{String: "https://example.com/schema-v2.json", Valid: true}
	s.Data = sql.NullString{String: `{"type":"array"}`, Valid: true}
}
