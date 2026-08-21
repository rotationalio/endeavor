package models_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/store/suite"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/store/models"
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
	t.Run("ValidReleaseParent", func(t *testing.T) {
		gen := &Generation{
			ReleaseID: ulid.NullULID{ULID: suite.ReleaseID, Valid: true},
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
			ReleaseID:    ulid.NullULID{ULID: suite.ReleaseID, Valid: true},
			ExperimentID: ulid.NullULID{ULID: suite.ExperimentID, Valid: true},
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

// Ensures generation counters remain nullable and survive generation
// persistence round trips.
func TestGenerationUsageCounterContract(t *testing.T) {
	t.Skip("TODO: verify generation counter persistence and nullable values")
}

// Ensures generation usage converts inference and tool counters into the
// aggregate usage delta used by parent records.
func TestGenerationUsageDeltaContract(t *testing.T) {
	t.Skip("TODO: verify generation usage delta conversion")
}
