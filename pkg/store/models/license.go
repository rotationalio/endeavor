package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/endeavor/pkg/slugify"
)

// Licenses are the legal agreements that models are subject to.
type License struct {
	tidal.BaseModel
	Name     string         // Name of the license
	Slug     string         // Slug for reference in URLs
	License  sql.NullString // Full text of the license agreement
	Category string         // License category (e.g. permissive, copyleft)
}

var (
	_ tidal.Model     = (*License)(nil)
	_ tidal.Preparer  = (*License)(nil)
	_ tidal.Validator = (*License)(nil)
)

//===========================================================================
// License Model Methods
//===========================================================================

var licenseFields = [7]string{
	"id",
	"name",
	"slug",
	"license",
	"category",
	"created",
	"modified",
}

// Scan reads a license row from the database.
func (l *License) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&l.ID,
		&l.Name,
		&l.Slug,
		&l.License,
		&l.Category,
		&l.Created,
		&l.Modified,
	)
}

// Fields returns the license columns for the given operation.
func (l *License) Fields(_ tidal.Operation) []string {
	return licenseFields[:]
}

// Params returns named arguments for insert and update operations.
func (l *License) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: l.ID},
			{Name: "name", Value: l.Name},
			{Name: "slug", Value: l.Slug},
			{Name: "license", Value: l.License},
			{Name: "category", Value: l.Category},
			{Name: "modified", Value: l.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: l.ID},
			{Name: "name", Value: l.Name},
			{Name: "slug", Value: l.Slug},
			{Name: "license", Value: l.License},
			{Name: "category", Value: l.Category},
			{Name: "created", Value: l.Created},
			{Name: "modified", Value: l.Modified},
		}
	}
}

// Prepare sets base timestamps and slug defaults before persistence.
func (l *License) Prepare(op tidal.Operation) {
	l.BaseModel.Prepare(op)

	if l.Slug == "" && l.Name != "" {
		l.Slug = slugify.Slugify(l.Name)
	}
}

// Validate checks required fields and VARCHAR limits before persistence.
func (l *License) Validate(op tidal.Operation) (err error) {
	if err = l.BaseModel.Validate(op); err != nil {
		return err
	}

	return joinValidation(err,
		requireSlugWhenName(l.Name, l.Slug),
		requireNonEmpty(l.Name),
		requireNonEmpty(l.Slug),
		requireMaxLength(l.Name, maxVarchar256),
		requireMaxLength(l.Slug, maxVarchar256),
		requireMaxLength(l.Category, maxVarchar256),
	)
}

// Compare provides a stable total ordering over all persisted License fields.
func (l *License) Compare(other *License) int {
	if l == nil || other == nil {
		if l == other {
			return 0
		}
		if l == nil {
			return -1
		}
		return 1
	}

	if c := l.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(l.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(l.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(l.License, other.License); c != 0 {
		return c
	}
	if c := strings.Compare(l.Category, other.Category); c != 0 {
		return c
	}
	if c := l.Created.Compare(other.Created); c != 0 {
		return c
	}
	return l.Modified.Compare(other.Modified)
}

// Equal reports whether two License values are field-for-field identical.
func (l *License) Equal(other *License) bool {
	if l == nil || other == nil {
		return l == other
	}
	return l.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (l *License) Resource() resource.Resource {
	return resource.License
}
