package api

// Model API types and conversions for storev2 LLM models.

import (
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/modality"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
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
	Links          NestedJSON        `json:"links,omitempty"`
	Author         string            `json:"author,omitzero"`
	Published      time.Time         `json:"published,omitzero"`
	LicenseID      ulid.ULID         `json:"license_id,omitzero"`
	InputModality  modality.Modality `json:"input_modality,omitzero"`
	OutputModality modality.Modality `json:"output_modality,omitzero"`
	Architecture   NestedJSON        `json:"architecture,omitempty"`
	Size           string            `json:"size,omitzero"`
	ContextSize    *int32            `json:"context_size,omitempty"`
	Parameters     NestedJSON        `json:"parameters,omitempty"`
	Pricing        NestedJSON        `json:"pricing,omitempty"`
	InputCost      *float64          `json:"input_cost,omitempty"`
	OutputCost     *float64          `json:"output_cost,omitempty"`
	TPMLimit       *int32            `json:"tpm_limit,omitempty"`
	RPMLimit       *int32            `json:"rpm_limit,omitempty"`
	Limits         NestedJSON        `json:"limits,omitempty"`
	IsModerated    *bool             `json:"is_moderated,omitempty"`
	EnergyUsage    NestedJSON        `json:"energy_usage,omitempty"`
	APIType        client.APIType    `json:"api_type,omitzero"`
	Endpoint       string            `json:"endpoint,omitzero"`
	AuthType       client.AuthType   `json:"auth_type,omitzero"`
	Credentials    ulid.ULID         `json:"credentials,omitzero"`
	UsageID        ulid.ULID         `json:"usage_id,omitzero"`
	Created        time.Time         `json:"created,omitzero"`
	Modified       time.Time         `json:"modified,omitzero"`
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
		ID:             m.ID,
		ProviderID:     ulidValue(m.ProviderID),
		Name:           m.Name,
		Slug:           m.Slug,
		Description:    stringValue(m.Description),
		Links:          jsonValue(m.Links),
		Author:         stringValue(m.Author),
		Published:      m.Published.Time(),
		LicenseID:      ulidValue(m.LicenseID),
		InputModality:  modalityValue(m.InputModality),
		OutputModality: modalityValue(m.OutputModality),
		Architecture:   jsonValue(m.Architecture),
		Size:           stringValue(m.Size),
		ContextSize:    int32Ptr(m.ContextSize),
		Parameters:     jsonValue(m.Parameters),
		Pricing:        jsonValue(m.Pricing),
		InputCost:      float64Ptr(m.InputCost),
		OutputCost:     float64Ptr(m.OutputCost),
		TPMLimit:       int32Ptr(m.TPMLimit),
		RPMLimit:       int32Ptr(m.RPMLimit),
		Limits:         jsonValue(m.Limits),
		IsModerated:    boolPtr(m.IsModerated),
		EnergyUsage:    jsonValue(m.EnergyUsage),
		APIType:        m.APIType,
		Endpoint:       stringValue(m.Endpoint),
		AuthType:       m.AuthType,
		Credentials:    ulidValue(m.Credentials),
		UsageID:        ulidValue(m.UsageID),
		Created:        m.Created.Time(),
		Modified:       m.Modified.Time(),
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

// Normalize trims user-controlled string fields before validation or conversion.
func (m *Model) Normalize() {
	if m == nil {
		return
	}

	m.Name = strings.TrimSpace(m.Name)
	m.Slug = strings.TrimSpace(m.Slug)
	m.Description = strings.TrimSpace(m.Description)
	m.Author = strings.TrimSpace(m.Author)
	m.Size = strings.TrimSpace(m.Size)
	m.Endpoint = strings.TrimSpace(m.Endpoint)
}

// Model converts the API model into a store model.
func (m *Model) Model() (*models.Model, error) {
	if m == nil {
		return nil, nil
	}

	m.Normalize()

	out := &models.Model{
		BaseModel:      tidal.BaseModel{ID: m.ID, Created: fields.Time(m.Created), Modified: fields.Time(m.Modified)},
		ProviderID:     nullULID(m.ProviderID),
		Name:           m.Name,
		Slug:           m.Slug,
		Description:    nullString(m.Description),
		Links:          nullJSON(m.Links),
		Author:         nullString(m.Author),
		Published:      fields.Time(m.Published),
		LicenseID:      nullULID(m.LicenseID),
		InputModality:  m.InputModality.NullModality(),
		OutputModality: m.OutputModality.NullModality(),
		Architecture:   nullJSON(m.Architecture),
		Size:           nullString(m.Size),
		ContextSize:    nullInt32FromPtr(m.ContextSize),
		Parameters:     nullJSON(m.Parameters),
		Pricing:        nullJSON(m.Pricing),
		InputCost:      nullFloat64FromPtr(m.InputCost),
		OutputCost:     nullFloat64FromPtr(m.OutputCost),
		TPMLimit:       nullInt32FromPtr(m.TPMLimit),
		RPMLimit:       nullInt32FromPtr(m.RPMLimit),
		Limits:         nullJSON(m.Limits),
		IsModerated:    nullBoolFromPtr(m.IsModerated),
		EnergyUsage:    nullJSON(m.EnergyUsage),
		APIType:        m.APIType,
		Endpoint:       nullString(m.Endpoint),
		AuthType:       m.AuthType,
		Credentials:    nullULID(m.Credentials),
		UsageID:        nullULID(m.UsageID),
	}

	return out, nil
}

//=============================================================================
// Model Validation
//=============================================================================

// Validate checks model payload constraints for create or update requests.
func (m *Model) Validate(create bool) (err error) {
	m.Normalize()

	if create && !m.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}
	if !create && m.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}
	if !m.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}
	if !m.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}
	if !m.UsageID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("usage_id"))
	}
	if create && m.ProviderID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("provider_id"))
	}
	if m.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}

	return err
}
