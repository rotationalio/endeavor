package suite

import (
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewModel returns an LLM model row for conformance tests.
func NewModel() *models.Model {
	suffix := ulid.MakeSecure().String()
	published := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	return &models.Model{
		ProviderID:     ulid.NullULID{ULID: ProviderID, Valid: true},
		Name:           fmt.Sprintf("Conformance Model %s", suffix),
		Description:    sql.NullString{String: "A conformance test model", Valid: true},
		Links:          fields.NullJSONB{JSONB: fields.JSONB(`{"docs":"https://example.com"}`), Valid: true},
		Author:         sql.NullString{Valid: true, String: "Conformance Author"},
		Published:      sql.NullTime{Valid: true, Time: published},
		InputModality:  modality.Text.NullModality(),
		OutputModality: modality.Image.NullModality(),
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

// UpdateModel mutates an LLM model row for update roundtrip tests.
func UpdateModel(m *models.Model) {
	published := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	m.Name = "Updated Conformance Model"
	m.Slug = "updated-conformance-model"
	m.Description = sql.NullString{String: "An updated conformance test model", Valid: true}
	m.Links = fields.NullJSONB{JSONB: fields.JSONB(`{"docs":"https://example.com/v2"}`), Valid: true}
	m.Author = sql.NullString{Valid: true, String: "Updated Author"}
	m.Published = sql.NullTime{Valid: true, Time: published}
	m.LicenseID = ulid.NullULID{}
	m.InputModality = (modality.Text | modality.Image).NullModality()
	m.OutputModality = modality.Audio.NullModality()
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

// EqualModel compares two model rows for equality.
func EqualModel(a, b *models.Model) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		EqualNullULID(a.ProviderID, b.ProviderID) &&
		a.Name == b.Name &&
		a.Slug == b.Slug &&
		a.Description == b.Description &&
		EqualNullJSONB(a.Links, b.Links) &&
		a.Author == b.Author &&
		EqualNullTime(a.Published, b.Published) &&
		EqualNullULID(a.LicenseID, b.LicenseID) &&
		a.InputModality == b.InputModality &&
		a.OutputModality == b.OutputModality &&
		EqualNullJSONB(a.Architecture, b.Architecture) &&
		a.Size == b.Size &&
		a.ContextSize == b.ContextSize &&
		EqualNullJSONB(a.Parameters, b.Parameters) &&
		EqualNullJSONB(a.Pricing, b.Pricing) &&
		EqualNullFloat64(a.InputCost, b.InputCost) &&
		EqualNullFloat64(a.OutputCost, b.OutputCost) &&
		a.TPMLimit == b.TPMLimit &&
		a.RPMLimit == b.RPMLimit &&
		EqualNullJSONB(a.Limits, b.Limits) &&
		a.IsModerated == b.IsModerated &&
		EqualNullJSONB(a.EnergyUsage, b.EnergyUsage) &&
		a.APIType == b.APIType &&
		a.Endpoint == b.Endpoint &&
		a.AuthType == b.AuthType &&
		EqualNullULID(a.Credentials, b.Credentials) &&
		EqualNullULID(a.UsageID, b.UsageID) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
