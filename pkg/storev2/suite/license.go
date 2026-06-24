package suite

import (
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewLicense returns a license row for conformance tests.
func NewLicense() *models.License {
	suffix := ulid.MakeSecure().String()
	return &models.License{
		Name:     fmt.Sprintf("Conformance License %s", suffix),
		License:  sql.NullString{String: "MIT License text", Valid: true},
		Category: "permissive",
	}
}

// UpdateLicense mutates a license row for update roundtrip tests.
func UpdateLicense(l *models.License) {
	l.Name = "Updated Conformance License"
	l.Slug = "updated-conformance-license"
	l.License = sql.NullString{String: "Apache License text", Valid: true}
	l.Category = "copyleft"
}

// EqualLicense compares two license rows for equality.
func EqualLicense(a, b *models.License) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Slug == b.Slug &&
		a.License == b.License &&
		a.Category == b.Category &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
