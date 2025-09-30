package models

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// BaseModel is the base model for all models in the database to manage IDs and
// timestamps consistently across all models.
type BaseModel struct {
	ID       ulid.ULID `json:"id"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
}

// The interface required for all Endeavor models.
type Model interface {
	Preparer
	Scan(Scanner) error
	Params() []any
}

// Scanner is an interface for *sql.Rows and *sql.Row so that models can implement how
// they scan fields into their struct without having to specify every field every time.
type Scanner interface {
	Scan(dest ...any) error
}

// Preparer is an interface for models that need to prepare or validate their fields
// before being created or updated in the database. This is called automatically by the
// store before creating or updating a model; the boolean should indicate if the
// Preparer believes the model needs to be created (e.g. an ID doesn't exist) and an
// error returned if the model is not in valid state to be applied to the database.
type Preparer interface {
	Prepare() (create bool, err error)
}

func (b *BaseModel) Prepare() (created bool, err error) {
	if b.ID.IsZero() {
		if !b.Created.IsZero() {
			return true, errors.ErrInvalidBaseModel
		}

		b.ID = ulid.MakeSecure()
		b.Created = time.Now().UTC()
		b.Modified = b.Created
		return true, nil
	}

	if b.Created.IsZero() {
		return false, errors.ErrInvalidBaseModel
	}

	b.Modified = time.Now().UTC()
	return false, nil
}
