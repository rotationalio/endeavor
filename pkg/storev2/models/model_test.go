package models_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Database Conformance Tests
//=============================================================================

// TestModelCRUDConformance verifies Model satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestModelCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*Model]{
		Table:  "models",
		Create: createConformanceModel,
		Update: updateConformanceModel,
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape, tsuite.CRUDScan, tsuite.CRUDRoundTrip},
	})
}

//=============================================================================
// Unit Tests
//=============================================================================

func TestModel_Prepare(t *testing.T) {
	t.Run("Create", func(t *testing.T) {
		model := &Model{Name: "GPT 4o"}
		model.Prepare(tidal.Create)

		assertBaseModelPrepared(t, &model.BaseModel, tidal.Create)
		require.Equal(t, "gpt-4o", model.Slug)
	})

	t.Run("Update", func(t *testing.T) {
		model := &Model{BaseModel: mvBase, Name: "GPT 4o"}
		model.Prepare(tidal.Update)

		assertBaseModelPrepared(t, &model.BaseModel, tidal.Update)
		require.Equal(t, "gpt-4o", model.Slug)
	})
}

func TestModel_ValidateInvalid(t *testing.T) {
	testCases := []struct {
		name      string
		model     *Model
		operation tidal.Operation
		err       error
	}{
		{
			name:      "missing name",
			model:     &Model{Slug: "gpt-4o"},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name:      "missing slug",
			model:     &Model{Name: ""},
			operation: tidal.Create,
			err:       errors.ErrNotNull,
		},
		{
			name: "name too long",
			model: &Model{
				Name: strings.Repeat("a", 257),
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
		{
			name: "author too long",
			model: &Model{
				Name:   "GPT 4o",
				Author: sql.NullString{Valid: true, String: strings.Repeat("a", 513)},
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
		{
			name: "size too long",
			model: &Model{
				Name: "GPT 4o",
				Size: sql.NullString{Valid: true, String: strings.Repeat("a", 65)},
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
		{
			name: "endpoint too long",
			model: &Model{
				Name:     "GPT 4o",
				Endpoint: sql.NullString{Valid: true, String: strings.Repeat("a", 2001)},
			},
			operation: tidal.Create,
			err:       errors.ErrConstraint,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tc.model.Prepare(tc.operation)
			err := tc.model.Validate(tc.operation)
			require.ErrorIs(t, err, tc.err)
		})
	}
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceModel() *Model {
	suffix := ulid.MakeSecure().String()
	published := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	return &Model{
		ProviderID:     ulid.NullULID{ULID: fxProviderID, Valid: true},
		Name:           fmt.Sprintf("Conformance Model %s", suffix),
		Description:    "A conformance test model",
		Links:          fields.NullJSONB{JSONB: fields.JSONB(`{"docs":"https://example.com"}`), Valid: true},
		Author:         sql.NullString{Valid: true, String: "Conformance Author"},
		Published:      sql.NullTime{Valid: true, Time: published},
		InputModality:  sql.NullInt16{Int16: 1, Valid: true},
		OutputModality: sql.NullInt16{Int16: 2, Valid: true},
		Architecture:   fields.NullJSONB{JSONB: fields.JSONB(`{"family":"transformer"}`), Valid: true},
		Size:           sql.NullString{Valid: true, String: "7B"},
		ContextSize:    sql.NullInt32{Int32: 8192, Valid: true},
		Parameters:     fields.NullJSONB{JSONB: fields.JSONB(`{"temperature":0.2}`), Valid: true},
		Pricing:        fields.NullJSONB{JSONB: fields.JSONB(`{"input":0.01}`), Valid: true},
		InputCost:      sql.NullFloat64{Float64: 0.01, Valid: true},
		OutputCost:     sql.NullFloat64{Float64: 0.02, Valid: true},
		TPMLimit:       sql.NullInt32{Int32: 1000, Valid: true},
		RPMLimit:       sql.NullInt32{Int32: 100, Valid: true},
		Limits:         fields.NullJSONB{JSONB: fields.JSONB(`{"rpm":100}`), Valid: true},
		IsModerated:    sql.NullBool{Bool: true, Valid: true},
		EnergyUsage:    fields.NullJSONB{JSONB: fields.JSONB(`{"kwh":0.1}`), Valid: true},
		APIType:        client.APITypeOpenAIChatCompletions,
		Endpoint:       sql.NullString{Valid: true, String: "https://example.com/v1"},
		AuthType:       client.AuthTypeAPIKey,
		UsageID:        ulid.NullULID{},
	}
}

func updateConformanceModel(m *Model) {
	published := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	m.Name = "Updated Conformance Model"
	m.Slug = "updated-conformance-model"
	m.Description = "An updated conformance test model"
	m.Links = fields.NullJSONB{JSONB: fields.JSONB(`{"docs":"https://example.com/v2"}`), Valid: true}
	m.Author = sql.NullString{Valid: true, String: "Updated Author"}
	m.Published = sql.NullTime{Valid: true, Time: published}
	m.LicenseID = ulid.NullULID{}
	m.InputModality = sql.NullInt16{Int16: 3, Valid: true}
	m.OutputModality = sql.NullInt16{Int16: 4, Valid: true}
	m.Architecture = fields.NullJSONB{JSONB: fields.JSONB(`{"family":"moe"}`), Valid: true}
	m.Size = sql.NullString{Valid: true, String: "13B"}
	m.ContextSize = sql.NullInt32{Int32: 16384, Valid: true}
	m.Parameters = fields.NullJSONB{JSONB: fields.JSONB(`{"temperature":0.8}`), Valid: true}
	m.Pricing = fields.NullJSONB{JSONB: fields.JSONB(`{"input":0.02}`), Valid: true}
	m.InputCost = sql.NullFloat64{Float64: 0.03, Valid: true}
	m.OutputCost = sql.NullFloat64{Float64: 0.04, Valid: true}
	m.TPMLimit = sql.NullInt32{Int32: 2000, Valid: true}
	m.RPMLimit = sql.NullInt32{Int32: 200, Valid: true}
	m.Limits = fields.NullJSONB{JSONB: fields.JSONB(`{"rpm":200}`), Valid: true}
	m.IsModerated = sql.NullBool{Bool: false, Valid: true}
	m.EnergyUsage = fields.NullJSONB{JSONB: fields.JSONB(`{"kwh":0.2}`), Valid: true}
	m.APIType = client.APITypeOpenAIResponses
	m.Endpoint = sql.NullString{Valid: true, String: "https://example.com/v2"}
	m.AuthType = client.AuthTypeToken
	m.Credentials = ulid.NullULID{}
}
