package api

// Model API types and conversions for storev2 LLM models.

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Types
//=============================================================================

// Model is the API representation of a storev2 LLM model.
type Model struct {
	ID             ulid.ULID         `json:"id,omitzero"`
	ProviderID     ulid.ULID         `json:"provider_id,omitzero"`
	Name           string            `json:"name"`
	Slug           string            `json:"slug,omitzero"`
	Description    string            `json:"description,omitzero"`
	Links          json.RawMessage   `json:"links,omitempty"`
	Author         string            `json:"author,omitzero"`
	Published      time.Time         `json:"published,omitzero"`
	LicenseID      ulid.ULID         `json:"license_id,omitzero"`
	InputModality  modality.Modality `json:"input_modality,omitzero"`
	OutputModality modality.Modality `json:"output_modality,omitzero"`
	Architecture   json.RawMessage   `json:"architecture,omitempty"`
	Size           string            `json:"size,omitzero"`
	ContextSize    *int32            `json:"context_size,omitempty"`
	Parameters     json.RawMessage   `json:"parameters,omitempty"`
	Pricing        json.RawMessage   `json:"pricing,omitempty"`
	InputCost      *float64          `json:"input_cost,omitempty"`
	OutputCost     *float64          `json:"output_cost,omitempty"`
	TPMLimit       *int32            `json:"tpm_limit,omitempty"`
	RPMLimit       *int32            `json:"rpm_limit,omitempty"`
	Limits         json.RawMessage   `json:"limits,omitempty"`
	IsModerated    *bool             `json:"is_moderated,omitempty"`
	EnergyUsage    json.RawMessage   `json:"energy_usage,omitempty"`
	APIType        client.APIType    `json:"api_type,omitzero"`
	Endpoint       string            `json:"endpoint,omitzero"`
	AuthType       client.AuthType   `json:"auth_type,omitzero"`
	Credentials    ulid.ULID         `json:"credentials,omitzero"`
	UsageID        ulid.ULID         `json:"usage_id,omitzero"`
	Created        time.Time         `json:"created"`
	Modified       time.Time         `json:"modified"`
}

// ModelList is the paginated list response for models.
type ModelList struct {
	Page   *paging.Page `json:"page"`
	Models []*Model     `json:"models"`
}

// ModelListQuery binds list query parameters for models.
type ModelListQuery struct {
	paging.PageQuery
}

//=============================================================================
// Model Constructors
//=============================================================================

// NewModel converts a store model into an API model.
func NewModel(m *models.Model) *Model {
	if m == nil {
		return nil
	}

	out := &Model{
		ID:       m.ID,
		Name:     m.Name,
		Slug:     m.Slug,
		APIType:  m.APIType,
		AuthType: m.AuthType,
		Created:  m.Created,
		Modified: m.Modified,
	}

	if m.ProviderID.Valid {
		out.ProviderID = m.ProviderID.ULID
	}
	if m.Description.Valid {
		out.Description = m.Description.String
	}
	if m.Links.Valid {
		out.Links = json.RawMessage(m.Links.JSONB)
	}
	if m.Author.Valid {
		out.Author = m.Author.String
	}
	if m.Published.Valid {
		out.Published = m.Published.Time
	}
	if m.LicenseID.Valid {
		out.LicenseID = m.LicenseID.ULID
	}
	if m.InputModality.Valid {
		out.InputModality = modality.Modality(m.InputModality.Int16)
	}
	if m.OutputModality.Valid {
		out.OutputModality = modality.Modality(m.OutputModality.Int16)
	}
	if m.Architecture.Valid {
		out.Architecture = json.RawMessage(m.Architecture.JSONB)
	}
	if m.Size.Valid {
		out.Size = m.Size.String
	}
	if m.ContextSize.Valid {
		v := m.ContextSize.Int32
		out.ContextSize = &v
	}
	if m.Parameters.Valid {
		out.Parameters = json.RawMessage(m.Parameters.JSONB)
	}
	if m.Pricing.Valid {
		out.Pricing = json.RawMessage(m.Pricing.JSONB)
	}
	if m.InputCost.Valid {
		v := m.InputCost.Float64
		out.InputCost = &v
	}
	if m.OutputCost.Valid {
		v := m.OutputCost.Float64
		out.OutputCost = &v
	}
	if m.TPMLimit.Valid {
		v := m.TPMLimit.Int32
		out.TPMLimit = &v
	}
	if m.RPMLimit.Valid {
		v := m.RPMLimit.Int32
		out.RPMLimit = &v
	}
	if m.Limits.Valid {
		out.Limits = json.RawMessage(m.Limits.JSONB)
	}
	if m.IsModerated.Valid {
		v := m.IsModerated.Bool
		out.IsModerated = &v
	}
	if m.EnergyUsage.Valid {
		out.EnergyUsage = json.RawMessage(m.EnergyUsage.JSONB)
	}
	if m.Endpoint.Valid {
		out.Endpoint = m.Endpoint.String
	}
	if m.Credentials.Valid {
		out.Credentials = m.Credentials.ULID
	}
	if m.UsageID.Valid {
		out.UsageID = m.UsageID.ULID
	}

	return out
}

// NewModelList builds a paginated model list response.
func NewModelList(models []*models.Model, query *paging.PageQuery) *ModelList {
	out := &ModelList{
		Page:   paging.NewPage(query),
		Models: make([]*Model, 0, len(models)),
	}

	for _, m := range models {
		if m == nil {
			continue
		}
		out.Models = append(out.Models, NewModel(m))
	}

	return out
}

//=============================================================================
// Model Conversions
//=============================================================================

// Model converts the API model into a store model.
func (m *Model) Model() (*models.Model, error) {
	if m == nil {
		return nil, nil
	}

	out := &models.Model{
		Name:     strings.TrimSpace(m.Name),
		Slug:     strings.TrimSpace(m.Slug),
		APIType:  m.APIType,
		AuthType: m.AuthType,
	}
	out.ID = m.ID
	out.Created = m.Created
	out.Modified = m.Modified

	if !m.ProviderID.IsZero() {
		out.ProviderID = ulid.NullULID{ULID: m.ProviderID, Valid: true}
	}
	if desc := strings.TrimSpace(m.Description); desc != "" {
		out.Description = sql.NullString{String: desc, Valid: true}
	}
	if len(m.Links) > 0 {
		out.Links = fields.NullJSONB{JSONB: fields.JSONB(m.Links), Valid: true}
	}
	if author := strings.TrimSpace(m.Author); author != "" {
		out.Author = sql.NullString{String: author, Valid: true}
	}
	if !m.Published.IsZero() {
		out.Published = sql.NullTime{Time: m.Published, Valid: true}
	}
	if !m.LicenseID.IsZero() {
		out.LicenseID = ulid.NullULID{ULID: m.LicenseID, Valid: true}
	}
	if m.InputModality > 0 {
		out.InputModality = sql.NullInt16{Int16: int16(m.InputModality), Valid: true}
	}
	if m.OutputModality > 0 {
		out.OutputModality = sql.NullInt16{Int16: int16(m.OutputModality), Valid: true}
	}
	if len(m.Architecture) > 0 {
		out.Architecture = fields.NullJSONB{JSONB: fields.JSONB(m.Architecture), Valid: true}
	}
	if size := strings.TrimSpace(m.Size); size != "" {
		out.Size = sql.NullString{String: size, Valid: true}
	}
	if m.ContextSize != nil {
		out.ContextSize = sql.NullInt32{Int32: *m.ContextSize, Valid: true}
	}
	if len(m.Parameters) > 0 {
		out.Parameters = fields.NullJSONB{JSONB: fields.JSONB(m.Parameters), Valid: true}
	}
	if len(m.Pricing) > 0 {
		out.Pricing = fields.NullJSONB{JSONB: fields.JSONB(m.Pricing), Valid: true}
	}
	if m.InputCost != nil {
		out.InputCost = sql.NullFloat64{Float64: *m.InputCost, Valid: true}
	}
	if m.OutputCost != nil {
		out.OutputCost = sql.NullFloat64{Float64: *m.OutputCost, Valid: true}
	}
	if m.TPMLimit != nil {
		out.TPMLimit = sql.NullInt32{Int32: *m.TPMLimit, Valid: true}
	}
	if m.RPMLimit != nil {
		out.RPMLimit = sql.NullInt32{Int32: *m.RPMLimit, Valid: true}
	}
	if len(m.Limits) > 0 {
		out.Limits = fields.NullJSONB{JSONB: fields.JSONB(m.Limits), Valid: true}
	}
	if m.IsModerated != nil {
		out.IsModerated = sql.NullBool{Bool: *m.IsModerated, Valid: true}
	}
	if len(m.EnergyUsage) > 0 {
		out.EnergyUsage = fields.NullJSONB{JSONB: fields.JSONB(m.EnergyUsage), Valid: true}
	}
	if endpoint := strings.TrimSpace(m.Endpoint); endpoint != "" {
		out.Endpoint = sql.NullString{String: endpoint, Valid: true}
	}
	if !m.Credentials.IsZero() {
		out.Credentials = ulid.NullULID{ULID: m.Credentials, Valid: true}
	}
	if !m.UsageID.IsZero() {
		out.UsageID = ulid.NullULID{ULID: m.UsageID, Valid: true}
	}

	return out, nil
}

//=============================================================================
// Model Validation
//=============================================================================

// Validate checks model payload constraints for create or update requests.
func (m *Model) Validate(create bool) (err error) {
	if create && !m.ID.IsZero() {
		err = ValidationError(err, ReadOnlyField("id"))
	}
	if !create && m.ID.IsZero() {
		err = ValidationError(err, MissingField("id"))
	}
	if !m.Created.IsZero() {
		err = ValidationError(err, ReadOnlyField("created"))
	}
	if !m.Modified.IsZero() {
		err = ValidationError(err, ReadOnlyField("modified"))
	}
	if !m.UsageID.IsZero() {
		err = ValidationError(err, ReadOnlyField("usage_id"))
	}

	if create && m.ProviderID.IsZero() {
		err = ValidationError(err, MissingField("provider_id"))
	}

	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	return err
}
