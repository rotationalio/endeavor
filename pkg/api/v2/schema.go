package api

// Schema API types and conversions for storev2 schemas.

import (
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/endeavor/pkg/slugify"
)

//=============================================================================
// Schema Types
//=============================================================================

// Schema is the API representation of a storev2 schema.
type Schema struct {
	DTO
	Name        string `json:"name"`
	Slug        string `json:"slug,omitzero"`
	Description string `json:"description,omitzero"`
	Strict      *bool  `json:"strict,omitempty"`
	MimeType    string `json:"mime_type"`
	Version     string `json:"version"`
	URI         string `json:"uri,omitzero"`
	Data        string `json:"data,omitzero"`
}

// SchemaList is the paginated list response for schemas.
type SchemaList struct {
	Page    *paging.Page `json:"page"`
	Schemas []*Schema    `json:"schemas"`
}

// SchemaListQuery binds list query parameters for schemas.
type SchemaListQuery struct {
	paging.PageQuery
	MimeType string `json:"mime_type,omitzero" form:"mime_type"`
}

//=============================================================================
// Schema Constructors
//=============================================================================

// NewSchema converts a store schema into an API schema.
func NewSchema(s *models.Schema) *Schema {
	if s == nil {
		return nil
	}

	out := &Schema{
		DTO:         DTO{ID: s.ID, Created: s.Created.Time(), Modified: s.Modified.Time()},
		Name:        s.Name,
		Slug:        s.Slug,
		Description: stringValue(s.Description),
		Strict:      boolPtr(s.Strict),
		MimeType:    s.MimeType,
		Version:     s.Version,
		URI:         stringValue(s.URI),
		Data:        stringValue(s.Data),
	}

	return out
}

// NewSchemaList builds a paginated schema list response.
func NewSchemaList(schemas []*models.Schema, query *paging.Page) *SchemaList {
	out := &SchemaList{
		Page:    query,
		Schemas: make([]*Schema, 0, len(schemas)),
	}

	for _, s := range schemas {
		if s == nil {
			continue
		}
		out.Schemas = append(out.Schemas, NewSchema(s))
	}

	return out
}

//=============================================================================
// Schema Conversions
//=============================================================================

// Normalize trims user-controlled string fields before validation or conversion.
func (s *Schema) Normalize() {
	if s == nil {
		return
	}

	s.Name = strings.TrimSpace(s.Name)
	s.Slug = strings.TrimSpace(s.Slug)
	s.Description = strings.TrimSpace(s.Description)
	s.MimeType = strings.TrimSpace(s.MimeType)
	s.Version = strings.TrimSpace(s.Version)
	s.URI = strings.TrimSpace(s.URI)
	s.Data = strings.TrimSpace(s.Data)
}

// Model converts the API schema into a store schema.
func (s *Schema) Model() (*models.Schema, error) {
	if s == nil {
		return nil, nil
	}

	s.Normalize()

	out := &models.Schema{
		BaseModel:   tidal.BaseModel{ID: s.ID, Created: fields.Time(s.Created), Modified: fields.Time(s.Modified)},
		Name:        s.Name,
		Slug:        s.Slug,
		Description: nullString(s.Description),
		Strict:      nullBoolFromPtr(s.Strict),
		MimeType:    s.MimeType,
		Version:     s.Version,
		URI:         nullString(s.URI),
		Data:        nullString(s.Data),
	}

	return out, nil
}

//=============================================================================
// Schema Validation
//=============================================================================

// Validate checks schema payload constraints for create or update requests.
func (s *Schema) Validate(method string) (err error) {
	s.Normalize()
	err = s.DTO.Validate(method)

	if s.Name == "" {
		err = errors.ValidationError(err, errors.MissingField("name"))
	}
	if s.MimeType == "" {
		err = errors.ValidationError(err, errors.MissingField("mime_type"))
	}
	if s.Version == "" {
		err = errors.ValidationError(err, errors.MissingField("version"))
	}
	if s.Slug != "" {
		if verr := slugify.Validate(s.Slug); verr != nil {
			err = errors.ValidationError(err, errors.IncorrectField("slug", verr.Error()))
		}
	}

	return err
}
