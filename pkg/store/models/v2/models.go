package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/ulid"
)

// BaseModel is the base model for all models in the database to manage IDs and
// timestamps consistently across all models.
type BaseModel struct {
	ID       ulid.ULID `json:"id"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
}

var (
	_ Preparer = (*BaseModel)(nil)
)

// The interface required for all Endeavor models.
type Model interface {
	// Used during select operations to scan the model from a database row.
	Scan(Operation, Scanner) error

	// Used during insert operations to supply the fields to the database, also used
	// during select operations to retrieve specific fields from the database.
	Fields(Operation) []string

	// Used during insert operations to supply the fields to the database. Note that
	// the names of the parameters must match the fields used in the database schema.
	Params(Operation) []sql.NamedArg
}

// Scanner is an interface for *sql.Rows and *sql.Row so that models can implement how
// they scan fields into their struct without having to specify every field every time.
type Scanner interface {
	Scan(dest ...any) error
}

// Prepare is an interface for models that need to prepare their fields before being
// created or updated in the database. This is called automatically by the store before
// creating or updating a model; an enum is passed in to indicate the database operation
// type, if no preparation is required for the specified operation, the Preparer should
// return nil.
type Preparer interface {
	Prepare(op Operation)
}

// Validator is an interface for models that need to have constraints validated before
// being created or updated -- these business rules are not enforced by the database,
// but may be mirrored by database constraints depending on the store type.
type Validator interface {
	Validate(op Operation) error
}

// If the ID is zero, then the model assumes we're creating a new record and adds the
// ID, created, and modified timestamps. If the ID is not zero, then the model assumes
// we're updating an existing record and only updates the modified timestamp.
func (b *BaseModel) Prepare(op Operation) {
	switch op {
	case Create:
		b.ID = ulid.MakeSecure()
		b.Created = time.Now().UTC()
		b.Modified = b.Created

	case Update:
		b.Modified = time.Now().UTC()
	}
}

func (b *BaseModel) IsZero() bool {
	return b == nil || (b.ID.IsZero() && b.Created.IsZero() && b.Modified.IsZero())
}
