package suite

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewGeneration returns a generation row for conformance tests.
func NewGeneration() *models.Generation {
	started := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	return &models.Generation{
		ReleaseID:      ulid.NullULID{ULID: ReleaseID, Valid: true},
		ExperimentID:   ulid.NullULID{},
		Title:          sql.NullString{String: "Conformance Generation", Valid: true},
		Error:          sql.NullString{String: "initial error", Valid: true},
		Invocations:    sql.NullInt64{Int64: 4, Valid: true},
		ToolCalls:      sql.NullInt64{Int64: 2, Valid: true},
		Context:        fields.NullJSONB{JSONB: fields.JSONB(`{"phase":"create"}`), Valid: true},
		Prompt:         fields.NullJSONB{JSONB: fields.JSONB(`[{"role": "user", "content": "conformance prompt"}]`), Valid: true},
		InputModality:  modality.Text.NullModality(),
		OutputModality: modality.Image.NullModality(),
		OutputText:     sql.NullString{String: "conformance output", Valid: true},
		Started:        fields.Time(started),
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

// UpdateGeneration mutates a generation row for update roundtrip tests.
func UpdateGeneration(g *models.Generation) {
	started := time.Date(2026, 3, 2, 14, 30, 0, 0, time.UTC)
	g.Title = sql.NullString{String: "Updated Conformance Generation", Valid: true}
	g.Error = sql.NullString{String: "updated error", Valid: true}
	g.Invocations = sql.NullInt64{Int64: 7, Valid: true}
	g.ToolCalls = sql.NullInt64{Int64: 5, Valid: true}
	g.Context = fields.NullJSONB{JSONB: fields.JSONB(`{"phase":"update"}`), Valid: true}
	g.Prompt = fields.NullJSONB{JSONB: fields.JSONB(`[{"role": "user", "content": "updated prompt"}]`), Valid: true}
	g.InputModality = (modality.Text | modality.Image).NullModality()
	g.OutputModality = modality.Audio.NullModality()
	g.OutputText = sql.NullString{String: "updated output", Valid: true}
	g.Started = fields.Time(started)
	g.Latency = sql.NullInt64{Int64: 200, Valid: true}
	g.InputTokens = sql.NullInt64{Int64: 11, Valid: true}
	g.OutputTokens = sql.NullInt64{Int64: 22, Valid: true}
	g.TotalTokens = sql.NullInt64{Int64: 33, Valid: true}
	g.TokenUsage = fields.NullJSONB{JSONB: fields.JSONB(`{"total":33}`), Valid: true}
	g.APICost = sql.NullFloat64{Float64: 0.03, Valid: true}
	g.EnergyCost = sql.NullFloat64{Float64: 0.04, Valid: true}
	g.EnergyUsage = fields.NullJSONB{JSONB: fields.JSONB(`{"kwh":0.2}`), Valid: true}
}

// NewGenerationMedia returns a generation media association for conformance tests.
func NewGenerationMedia() *models.GenerationMedia {
	return &models.GenerationMedia{
		GenerationID: GenerationID,
		MediaID:      MediaID,
		IsOutput:     false,
	}
}
