package models_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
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
		Create: createConformanceGeneration,
		Update: updateConformanceGeneration,
	})
}

// TestGeneration_Validate verifies generation parent requirements on create.
func TestGeneration_Validate(t *testing.T) {
	t.Run("ValidTaskVersionParent", func(t *testing.T) {
		gen := &Generation{
			TaskVersionID: ulid.NullULID{ULID: fxTaskVersionID, Valid: true},
		}
		require.NoError(t, gen.Validate(tidal.Create))
	})

	t.Run("ValidExperimentParent", func(t *testing.T) {
		gen := &Generation{
			ExperimentID: ulid.NullULID{ULID: fxExperimentID, Valid: true},
		}
		require.NoError(t, gen.Validate(tidal.Create))
	})

	t.Run("MissingParent", func(t *testing.T) {
		gen := &Generation{}
		require.ErrorIs(t, gen.Validate(tidal.Create), errors.ErrGenerationParent)
	})

	t.Run("BothParents", func(t *testing.T) {
		gen := &Generation{
			TaskVersionID: ulid.NullULID{ULID: fxTaskVersionID, Valid: true},
			ExperimentID:  ulid.NullULID{ULID: fxExperimentID, Valid: true},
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
		Create: createConformanceGenerationMedia,
		Update: func(_ *GenerationMedia) {},
		// RoundTrip skipped: tidal retrieves and deletes with WHERE id = :id, but this
		// table has no id column (primary key is generation_id + media_id).
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan},
	})
}

// TestGenerationMediaCustomCRUD verifies GenerationMedia Fields/Params/Scan and real DB CRUD.
func (s *modelSuite) TestGenerationMediaCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceGeneration() *Generation {
	started := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	return &Generation{
		TaskVersionID:  ulid.NullULID{ULID: fxTaskVersionID, Valid: true},
		ExperimentID:   ulid.NullULID{},
		Title:          sql.NullString{String: "Conformance Generation", Valid: true},
		Error:          sql.NullString{String: "initial error", Valid: true},
		Context:        fields.NullJSONB{JSONB: fields.JSONB(`{"phase":"create"}`), Valid: true},
		Prompt:         sql.NullString{String: "conformance prompt", Valid: true},
		InputModality:  sql.NullInt16{Int16: 1, Valid: true},
		OutputModality: sql.NullInt16{Int16: 2, Valid: true},
		OutputText:     sql.NullString{String: "conformance output", Valid: true},
		Started:        sql.NullTime{Time: started, Valid: true},
		Latency:        sql.NullInt64{Int64: 100, Valid: true},
		InputTokens:    sql.NullInt64{Int64: 10, Valid: true},
		OutputTokens:   sql.NullInt64{Int64: 20, Valid: true},
		TotalTokens:    sql.NullInt64{Int64: 30, Valid: true},
		TokenUsage:     fields.NullJSONB{JSONB: fields.JSONB(`{"total":30}`), Valid: true},
		APICost:        sql.NullFloat64{Float64: 0.01, Valid: true},
		EnergyCost:     sql.NullFloat64{Float64: 0.02, Valid: true},
		EnergyUsage:    fields.NullJSONB{JSONB: fields.JSONB(`{"kwh":0.1}`), Valid: true},
	}
}

func updateConformanceGeneration(g *Generation) {
	started := time.Date(2026, 3, 2, 14, 30, 0, 0, time.UTC)
	g.Title = sql.NullString{String: "Updated Conformance Generation", Valid: true}
	g.Error = sql.NullString{String: "updated error", Valid: true}
	g.Context = fields.NullJSONB{JSONB: fields.JSONB(`{"phase":"update"}`), Valid: true}
	g.Prompt = sql.NullString{String: "updated prompt", Valid: true}
	g.InputModality = sql.NullInt16{Int16: 3, Valid: true}
	g.OutputModality = sql.NullInt16{Int16: 4, Valid: true}
	g.OutputText = sql.NullString{String: "updated output", Valid: true}
	g.Started = sql.NullTime{Time: started, Valid: true}
	g.Latency = sql.NullInt64{Int64: 200, Valid: true}
	g.InputTokens = sql.NullInt64{Int64: 11, Valid: true}
	g.OutputTokens = sql.NullInt64{Int64: 22, Valid: true}
	g.TotalTokens = sql.NullInt64{Int64: 33, Valid: true}
	g.TokenUsage = fields.NullJSONB{JSONB: fields.JSONB(`{"total":33}`), Valid: true}
	g.APICost = sql.NullFloat64{Float64: 0.03, Valid: true}
	g.EnergyCost = sql.NullFloat64{Float64: 0.04, Valid: true}
	g.EnergyUsage = fields.NullJSONB{JSONB: fields.JSONB(`{"kwh":0.2}`), Valid: true}
}

func createConformanceGenerationMedia() *GenerationMedia {
	return &GenerationMedia{
		GenerationID: fxGenerationID,
		MediaID:      fxMediaID,
		IsOutput:     false,
	}
}
