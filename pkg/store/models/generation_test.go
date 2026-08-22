package models_test

import (
	"database/sql"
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

// Ensure that generation counters propogate to the output usage object
func TestGenerationUsageDelta(t *testing.T) {
	// Set up a generation with the persisted counters and a terminal error.
	generation := &Generation{
		Invocations: sql.NullInt64{Int64: 3, Valid: true},
		ToolCalls:   sql.NullInt64{Int64: 2, Valid: true},
		Error:       sql.NullString{String: "terminal", Valid: true},
	}

	// Convert the generation into its parent-usage delta and assert the fields
	// that are intentionally retained.
	usage := generation.Usage()

	require.Equal(t, uint64(3), usage.Invocations)
	require.Equal(t, uint64(1), usage.Errors)
}

// Verifies older generations default
// to one inference invocation when no counter was persisted.
func TestGenerationUsageDeltaLegacyInvocation(t *testing.T) {
	usage := (&Generation{}).Usage()
	require.Equal(t, uint64(1), usage.Invocations)
}
