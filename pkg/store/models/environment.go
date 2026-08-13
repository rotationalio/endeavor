package models

import (
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// Environment is a persisted deployment environment row.
type Environment struct {
	tidal.BaseModel
	Name        string
	Slug        string
	Description sql.NullString
	Version     sql.NullString
	Region      sql.NullInt16
	ProviderID  ulid.NullULID
	IsDefault   bool

	// Associated resources
	Provider *Provider
}

var (
	_ tidal.Model     = (*Environment)(nil)
	_ tidal.Preparer  = (*Environment)(nil)
	_ tidal.Validator = (*Environment)(nil)
)

var environmentFields = [10]string{
	"id",
	"name",
	"slug",
	"description",
	"version",
	"region",
	"provider_id",
	"is_default",
	"created",
	"modified",
}

func (e *Environment) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&e.ID,
		&e.Name,
		&e.Slug,
		&e.Description,
		&e.Version,
		&e.Region,
		&e.ProviderID,
		&e.IsDefault,
		&e.Created,
		&e.Modified,
	)
}

func (e *Environment) Fields(_ tidal.Operation) []string {
	return environmentFields[:]
}

func (e *Environment) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: e.Name},
			{Name: "slug", Value: e.Slug},
			{Name: "description", Value: e.Description},
			{Name: "version", Value: e.Version},
			{Name: "region", Value: e.Region},
			{Name: "provider_id", Value: e.ProviderID},
			{Name: "is_default", Value: e.IsDefault},
			{Name: "modified", Value: e.Modified},
			{Name: "id", Value: e.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: e.ID},
			{Name: "name", Value: e.Name},
			{Name: "slug", Value: e.Slug},
			{Name: "description", Value: e.Description},
			{Name: "version", Value: e.Version},
			{Name: "region", Value: e.Region},
			{Name: "provider_id", Value: e.ProviderID},
			{Name: "is_default", Value: e.IsDefault},
			{Name: "created", Value: e.Created},
			{Name: "modified", Value: e.Modified},
		}
	}
}

func (e *Environment) Prepare(op tidal.Operation) {
	e.BaseModel.Prepare(op)
	if e.Slug == "" && e.Name != "" {
		e.Slug = slugify.Slugify(e.Name)
	}
}

func (e *Environment) Validate(op tidal.Operation) (err error) {
	if err = e.BaseModel.Validate(op); err != nil {
		return err
	}
	return joinValidation(err,
		requireSlugWhenName(e.Name, e.Slug),
		requireNonEmpty(e.Name),
		requireNonEmpty(e.Slug),
		requireMaxLength(e.Name, maxVarchar256),
		requireMaxLength(e.Slug, maxVarchar256),
		requireNullStringMaxLength(e.Version, maxVarchar64),
	)
}

// Compare provides a stable total ordering over all persisted Environment fields.
func (e *Environment) Compare(other *Environment) int {
	if e == nil || other == nil {
		if e == other {
			return 0
		}
		if e == nil {
			return -1
		}
		return 1
	}

	if c := e.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(e.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(e.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(e.Description, other.Description); c != 0 {
		return c
	}
	if c := CompareNullString(e.Version, other.Version); c != 0 {
		return c
	}
	if e.Region.Valid != other.Region.Valid {
		if e.Region.Valid {
			return 1
		}
		return -1
	}
	if e.Region.Valid {
		switch {
		case e.Region.Int16 < other.Region.Int16:
			return -1
		case e.Region.Int16 > other.Region.Int16:
			return 1
		}
	}
	if c := CompareNullULID(e.ProviderID, other.ProviderID); c != 0 {
		return c
	}
	if c := CompareBool(e.IsDefault, other.IsDefault); c != 0 {
		return c
	}
	if c := e.Created.Compare(other.Created); c != 0 {
		return c
	}
	return e.Modified.Compare(other.Modified)
}

// Equal reports whether two Environment values are field-for-field identical.
func (e *Environment) Equal(other *Environment) bool {
	if e == nil || other == nil {
		return e == other
	}
	return e.Compare(other) == 0
}

//============================================================================
// Resource and Identifiers
//============================================================================

func (e *Environment) Resource() resource.Resource {
	return resource.Environment
}

func (e *Environment) Identifiers() []sql.NamedArg {
	if !e.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: e.ID},
		}
	}

	if e.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: e.Slug},
		}
	}

	// Store should return an error if no identifier is provided.
	return nil
}

func (e *Environment) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		e.ID = id
	case string:
		e.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}
