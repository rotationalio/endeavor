package api

// Schema API types and conversions for storev2 schemas.

import (
	"io"
	"mime/multipart"
	"strings"

	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/semver"
	"go.rtnl.ai/x/validation"
)

//=============================================================================
// Schema Types
//=============================================================================

// Schema is the API representation of a storev2 schema.
type Schema struct {
	DTO
	Name        string                `json:"name" form:"name"`
	Slug        string                `json:"slug,omitzero" form:"slug"`
	Description string                `json:"description,omitzero" form:"description"`
	Strict      *bool                 `json:"strict,omitempty" form:"strict"`
	MimeType    string                `json:"mime_type" form:"mime_type"`
	Version     string                `json:"version" form:"version"`
	URI         string                `json:"uri,omitzero" form:"uri"`
	Data        string                `json:"data,omitzero"`
	File        *multipart.FileHeader `form:"file"`
}

// SchemaInput is the writable subset of [Schema], without id, created, or modified.
type SchemaInput struct {
	Name        string `json:"name" jsonschema:"Name of the schema."`
	Slug        string `json:"slug,omitzero" jsonschema:"Optional URL slug."`
	Description string `json:"description,omitzero" jsonschema:"Optional description."`
	Strict      *bool  `json:"strict,omitempty" jsonschema:"Whether the schema is enforced strictly."`
	MimeType    string `json:"mime_type" jsonschema:"Mime type of the schema data, e.g. application/schema+json."`
	Version     string `json:"version" jsonschema:"Schema version."`
	URI         string `json:"uri,omitzero" jsonschema:"Optional URI of the schema."`
	Data        string `json:"data,omitzero" jsonschema:"The schema document as a string."`
}

// API converts the input to a [Schema]; a nil receiver returns nil.
func (in *SchemaInput) API() *Schema {
	if in == nil {
		return nil
	}
	return &Schema{
		Name:        in.Name,
		Slug:        in.Slug,
		Description: in.Description,
		Strict:      in.Strict,
		MimeType:    in.MimeType,
		Version:     in.Version,
		URI:         in.URI,
		Data:        in.Data,
	}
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

// Read data from the multipart file and populate the schema object.
func (s *Schema) ReadFile() (err error) {
	var (
		file multipart.File
		data []byte
	)

	if s.File != nil {
		if s.Name == "" {
			s.Name = s.File.Filename
		}

		if s.Data == "" {
			if file, err = s.File.Open(); err != nil {
				return validation.Error(err, validation.Invalid("file", "could not read uploaded file"))
			}

			if data, err = io.ReadAll(file); err != nil {
				return err
			}

			// MIME sniffing reports JSON Schema as plain text. Default to Horizon's
			// supported schema type and let schema validation check the content.
			if s.MimeType == "" {
				s.MimeType = mime.ApplicationSchemaJSON.String()
			}

			s.Data = string(data)
		}
	}

	return nil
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

func (s *Schema) Horizon() (out *schema.Schema, err error) {
	out = &schema.Schema{
		Name:        s.Name,
		Description: s.Description,
		URI:         s.URI,
		Data:        s.Data,
	}

	if s.Strict != nil {
		out.Strict = *s.Strict
	}

	if out.MimeType, err = mime.ParseMimeType(s.MimeType); err != nil {
		return nil, validation.Incorrect("mime_type", err.Error())
	}

	if out.Version, err = semver.Parse(s.Version); err != nil {
		return nil, validation.Incorrect("version", err.Error())
	}

	return out, nil
}

// Validate checks schema payload constraints for create or update requests.
func (s *Schema) Validate(method string) (err error) {
	s.Normalize()
	err = s.DTO.Validate(method)

	if s.Name == "" {
		err = validation.Error(err, validation.Missing("name"))
	}
	if s.MimeType == "" {
		err = validation.Error(err, validation.Missing("mime_type"))
	}
	if s.Version == "" {
		err = validation.Error(err, validation.Missing("version"))
	}
	if s.Slug != "" {
		if verr := slugify.Validate(s.Slug); verr != nil {
			err = validation.Error(err, validation.Incorrect("slug", verr.Error()))
		}
	}

	// Validate the schema data
	if schema, verr := s.Horizon(); verr != nil {
		err = validation.Error(err, verr)
	} else if _, verr := schema.Resolve(); verr != nil {
		err = validation.Error(err, validation.Incorrect("data", verr.Error()))
	}

	return err
}
