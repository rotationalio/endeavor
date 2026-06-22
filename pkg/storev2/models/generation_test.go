package models_test

import (
	"database/sql"
	"testing"

	"go.rtnl.ai/endeavor/pkg/storev2/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Generation
//=============================================================================

// TestGenerationCRUDConformance verifies Generation satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestGenerationCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Generation]{
		Table:  "generations",
		Create: suite.NewGeneration,
		Update: suite.UpdateGeneration,
	})
}

// TestGeneration_Validate verifies generation parent requirements on create.
func TestGeneration_Validate(t *testing.T) {
	t.Run("ValidTaskVersionParent", func(t *testing.T) {
		gen := &Generation{
			TaskVersionID: ulid.NullULID{ULID: suite.TaskVersionID, Valid: true},
		}
		require.NoError(t, gen.Validate(tidal.Create))
	})

	t.Run("ValidExperimentParent", func(t *testing.T) {
		gen := &Generation{
			ExperimentID: ulid.NullULID{ULID: suite.ExperimentID, Valid: true},
		}
		require.NoError(t, gen.Validate(tidal.Create))
	})

	t.Run("MissingParent", func(t *testing.T) {
		gen := &Generation{}
		require.ErrorIs(t, gen.Validate(tidal.Create), errors.ErrGenerationParent)
	})

	t.Run("BothParents", func(t *testing.T) {
		gen := &Generation{
			TaskVersionID: ulid.NullULID{ULID: suite.TaskVersionID, Valid: true},
			ExperimentID:  ulid.NullULID{ULID: suite.ExperimentID, Valid: true},
		}
		require.ErrorIs(t, gen.Validate(tidal.Create), errors.ErrGenerationParent)
	})
}

//=============================================================================
// GenerationMedia
//=============================================================================

// TestGenerationMediaCRUDConformance verifies GenerationMedia satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestGenerationMediaCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*GenerationMedia]{
		Table:  "generation_media",
		Create: suite.NewGenerationMedia,
		Update: func(_ *GenerationMedia) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is generation_id + media_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestGenerationMediaCustomCRUD verifies GenerationMedia Fields/Params/Scan and real DB CRUD.
func (s *modelSuite) TestGenerationMediaCustomCRUD() {
	testCompositeRoundTrip(s, "generation_media", []string{"generation_id", "media_id"},
		func() *GenerationMedia { return suite.NewGenerationMedia() },
		func(row *GenerationMedia) []sql.NamedArg {
			return []sql.NamedArg{
				sql.Named("generation_id", row.GenerationID),
				sql.Named("media_id", row.MediaID),
			}
		},
	)
}
