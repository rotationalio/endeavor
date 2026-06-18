package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/x/slugify"
)

// Licenses are the legal agreements that models are subject to.
type License struct {
	tidal.BaseModel
	Name     string // Name of the license
	Slug     string // Slug for reference in URLs
	License  string // Full text of the license agreement
	Category string // License category (e.g. permissive, copyleft)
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

	if l.Name != "" && l.Slug == "" {
		err = errors.Join(err, errors.ErrEmptySlug)
	}

	return joinValidation(err,
		requireNonEmpty(l.Name),
		requireNonEmpty(l.Slug),
		requireMaxLength(l.Name, maxVarchar256),
		requireMaxLength(l.Slug, maxVarchar256),
		requireMaxLength(l.Category, maxVarchar256),
	)
}
