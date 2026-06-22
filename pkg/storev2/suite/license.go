package suite

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewLicense returns a license row for conformance tests.
func NewLicense() *models.License {
	suffix := ulid.MakeSecure().String()
	return &models.License{
		Name:     fmt.Sprintf("Conformance License %s", suffix),
		License:  "MIT License text",
		Category: "permissive",
	}
}

// UpdateLicense mutates a license row for update roundtrip tests.
func UpdateLicense(l *models.License) {
	l.Name = "Updated Conformance License"
	l.Slug = "updated-conformance-license"
	l.License = "Apache License text"
	l.Category = "copyleft"
}
