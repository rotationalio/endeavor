package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// NewEnvironment returns an environment row for conformance tests.
func NewEnvironment() *models.Environment {
	return &models.Environment{
		Name:        "Conformance Environment",
		Slug:        "conformance-environment",
		Description: sql.NullString{String: "Conformance environment description", Valid: true},
		Version:     sql.NullString{String: "1.0.0", Valid: true},
		Region:      sql.NullInt16{Int16: 1, Valid: true},
		ProviderID:  ulid.NullULID{ULID: ProviderID, Valid: true},
	}
}

// UpdateEnvironment mutates an environment row for update roundtrip tests.
func UpdateEnvironment(e *models.Environment) {
	e.Name = "Updated Conformance Environment"
	e.Slug = "updated-conformance-environment"
	e.Description = sql.NullString{String: "Updated conformance environment description", Valid: true}
	e.Version = sql.NullString{String: "2.0.0", Valid: true}
	e.Region = sql.NullInt16{Int16: 2, Valid: true}
}
