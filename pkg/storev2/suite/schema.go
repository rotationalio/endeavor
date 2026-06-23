package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// NewSchema returns a schema row for conformance tests.
func NewSchema() *models.Schema {
	return &models.Schema{
		Name:        "Conformance Schema",
		Description: sql.NullString{String: "Conformance schema description", Valid: true},
		Strict:      sql.NullBool{Bool: true, Valid: true},
		MimeType:    "application/json",
		Version:     "1.0.0",
		URI:         sql.NullString{String: "https://example.com/schema.json", Valid: true},
		Data:        sql.NullString{String: `{"type":"object"}`, Valid: true},
	}
}

// UpdateSchema mutates a schema row for update roundtrip tests.
func UpdateSchema(s *models.Schema) {
	s.Name = "Updated Conformance Schema"
	s.Slug = "updated-conformance-schema"
	s.Description = sql.NullString{String: "Updated conformance schema description", Valid: true}
	s.Strict = sql.NullBool{Bool: false, Valid: true}
	s.MimeType = "application/xml"
	s.Version = "2.0.0"
	s.URI = sql.NullString{String: "https://example.com/schema-v2.json", Valid: true}
	s.Data = sql.NullString{String: `{"type":"array"}`, Valid: true}
}

// EqualSchema compares two schema rows for equality.
func EqualSchema(a, b *models.Schema) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Slug == b.Slug &&
		a.Description == b.Description &&
		a.Strict == b.Strict &&
		a.MimeType == b.MimeType &&
		a.Version == b.Version &&
		a.URI == b.URI &&
		a.Data == b.Data &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
