package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// NewEnvironment returns an environment row for conformance tests.
func NewEnvironment() *models.Environment {
	return &models.Environment{
		Name:        "Conformance Environment",
		Description: sql.NullString{String: "Conformance environment description", Valid: true},
		Version:     sql.NullString{String: "1.0.0", Valid: true},
		Region:      sql.NullInt16{Int16: 1, Valid: true},
		ProviderID:  ProviderID,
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

// EqualEnvironment compares two environment rows for equality.
func EqualEnvironment(a, b *models.Environment) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Slug == b.Slug &&
		a.Description == b.Description &&
		a.Version == b.Version &&
		a.Region == b.Region &&
		a.ProviderID == b.ProviderID &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
